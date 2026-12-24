//go:build windows

package backend

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

const (
	updateWaiterLogName = "install-waiter.log"
	// PowerShell 冷启动、杀软扫描脚本文件时首条日志可能延迟数秒写出，
	// 3 秒太激进，会把已经启动的等待脚本误判成没启动。
	updateWaiterReadyTimeout = 10 * time.Second
)

func (a *App) launchUpdateWaiter(pending UpdatePendingInfo) error {
	dir := a.updateDataPath("updates")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	scriptPath := filepath.Join(dir, fmt.Sprintf("wait-install-%d.ps1", os.Getpid()))
	logPath := filepath.Join(dir, updateWaiterLogName)
	_ = os.Remove(logPath)

	script := `param([int]$TargetPid, [string]$Installer, [string]$RelaunchPath)
$ErrorActionPreference = 'Continue'
$logPath = Join-Path $PSScriptRoot 'install-waiter.log'
function Write-Log([string]$Message) {
    "[$(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')] $Message" | Out-File -LiteralPath $logPath -Append -Encoding utf8
}
Write-Log "waiter started: pid=$TargetPid installer=$Installer relaunch=$RelaunchPath"
$deadline = (Get-Date).AddMinutes(30)
while ((Get-Process -Id $TargetPid -ErrorAction SilentlyContinue) -and ((Get-Date) -lt $deadline)) {
    Start-Sleep -Milliseconds 400
}
if (-not (Test-Path -LiteralPath $Installer)) {
    Write-Log "installer missing: $Installer"
    exit 1
}
$before = $null
if ($RelaunchPath -and (Test-Path -LiteralPath $RelaunchPath)) {
    $before = (Get-Item -LiteralPath $RelaunchPath).LastWriteTimeUtc
}

# Silent install: NSIS /S shows no UI; this script relaunches the new version afterwards.
# The installer can still pop a MessageBox for locked files even in silent mode, so a timeout
# is required to avoid waiting forever without either relaunching or reporting an error.
$silentOk = $false
$installStuck = $false
for ($attempt = 1; $attempt -le 3; $attempt++) {
    try {
        $proc = Start-Process -FilePath $Installer -ArgumentList '/S' -PassThru -ErrorAction Stop
        if (-not $proc.WaitForExit(180000)) {
            Write-Log "silent install still running after 180s (attempt $attempt), leaving it to the user"
            $installStuck = $true
            break
        }
        Write-Log "silent install finished (attempt $attempt) exit=$($proc.ExitCode)"
        if ($proc.ExitCode -eq 0) { $silentOk = $true; break }
    } catch {
        Write-Log "silent install failed (attempt $attempt): $($_.Exception.Message)"
        Start-Sleep -Seconds 2
    }
}

$after = $null
if ($RelaunchPath -and (Test-Path -LiteralPath $RelaunchPath)) {
    $after = (Get-Item -LiteralPath $RelaunchPath).LastWriteTimeUtc
}
if ($silentOk -and $before -and $after -and ($before -eq $after)) {
    Write-Log 'silent install left executable unchanged, falling back to interactive installer'
    $silentOk = $false
}

if (-not $silentOk -and -not $installStuck) {
    # Fall back to the visible installer wizard on silent failure so the user sees something.
    try {
        Start-Process -FilePath $Installer -ErrorAction Stop
        Write-Log 'interactive installer launched'
    } catch {
        Write-Log "interactive installer failed: $($_.Exception.Message)"
    }
    Remove-Item -LiteralPath $PSCommandPath -Force -ErrorAction SilentlyContinue
    exit 1
}
if ($installStuck) {
    # An installer instance is already running; do not start a second one.
    Remove-Item -LiteralPath $PSCommandPath -Force -ErrorAction SilentlyContinue
    exit 1
}

if ($RelaunchPath -and (Test-Path -LiteralPath $RelaunchPath)) {
    try {
        Start-Process -FilePath $RelaunchPath -ErrorAction Stop
        Write-Log "application relaunched: $RelaunchPath"
    } catch {
        Write-Log "relaunch failed: $($_.Exception.Message)"
    }
}
Remove-Item -LiteralPath $PSCommandPath -Force -ErrorAction SilentlyContinue
exit 0
`
	// 纯 ASCII 脚本 + UTF-8 BOM：PowerShell 5.1 在中文(GBK)区域下读取无 BOM 的 UTF-8
	// 会按 ANSI 解码，注释中的多字节序列可能吞掉换行导致解析失败、脚本秒退且不写日志。
	// 双保险避免今后有人在脚本里加入非 ASCII 字符时重蹈覆辙。
	scriptContent := append([]byte{0xEF, 0xBB, 0xBF}, []byte(script)...)
	if err := os.WriteFile(scriptPath, scriptContent, 0o644); err != nil {
		return err
	}

	// 安装完成后由等待脚本重新拉起新版本，路径取当前进程的可执行文件。
	relaunchPath, exeErr := os.Executable()
	if exeErr != nil {
		relaunchPath = ""
	}
	cmd := exec.Command(
		"powershell.exe",
		"-NoProfile",
		"-WindowStyle", "Hidden",
		"-ExecutionPolicy", "Bypass",
		"-File", scriptPath,
		strconv.Itoa(pending.PID),
		pending.InstallerPath,
		relaunchPath,
	)
	// 不能用 DETACHED_PROCESS：该标志下 powershell.exe 会立即退出，等待脚本根本不执行。
	// CREATE_NO_WINDOW 保证无窗口，CREATE_NEW_PROCESS_GROUP 让脚本在应用退出后继续存活。
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow | syscall.CREATE_NEW_PROCESS_GROUP}
	if err := cmd.Start(); err != nil {
		_ = os.Remove(scriptPath)
		return fmt.Errorf("启动更新等待脚本失败: %w", err)
	}
	// 等待脚本写第一条日志再放行：否则界面已经退出、安装包却不会被拉起。
	if err := waitUpdateWaiterReady(logPath, cmd, updateWaiterReadyTimeout); err != nil {
		_ = os.Remove(scriptPath)
		return err
	}
	return nil
}

// waitUpdateWaiterReady 等待脚本写出就绪日志。超时不等于启动失败：PowerShell
// 冷启动或被安全软件拦截时日志会延迟，只要进程还活着就说明脚本正在执行，应放行，
// 否则会把正常安装误判成失败并取消退出。仅当进程确实已退出才返回错误。
func waitUpdateWaiterReady(logPath string, cmd *exec.Cmd, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		if data, err := os.ReadFile(logPath); err == nil && strings.Contains(string(data), "waiter started") {
			return nil
		}
		if time.Now().After(deadline) {
			if processStillRunning(cmd) {
				return nil
			}
			return fmt.Errorf("安装等待脚本未能启动，已取消退出安装；请重试或手动运行安装包")
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// processStillRunning 用 WaitForSingleObject(pid, 0) 判断子进程是否仍在运行，
// 不阻塞、不吞掉退出码（这里没有调用 cmd.Wait，不会与 Go 的进程回收冲突）。
func processStillRunning(cmd *exec.Cmd) bool {
	if cmd == nil || cmd.Process == nil {
		return false
	}
	handle, err := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(cmd.Process.Pid))
	if err != nil {
		return false
	}
	defer windows.CloseHandle(handle)
	waitResult, err := windows.WaitForSingleObject(handle, 0)
	if err != nil {
		return false
	}
	return waitResult == uint32(windows.WAIT_TIMEOUT)
}
