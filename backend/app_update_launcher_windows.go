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
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	updateWaiterLogName = "install-waiter.log"
	// PowerShell 冷启动、杀软扫描脚本文件时首条日志可能延迟数秒写出，
	// 3 秒太激进，会把已经启动的等待脚本误判成没启动。
	updateWaiterReadyTimeout = 10 * time.Second
	// 提权启动要等 UAC 授权与 PowerShell 冷启动，日志就绪超时放宽。
	updateWaiterElevatedReadyTimeout = 30 * time.Second

	errorCancelled = syscall.Errno(1223)

	// SEE_MASK_NOCLOSEPROCESS 让 ShellExecuteEx 返回提权进程句柄，
	// 等待脚本未就绪时可以及时终止并清理，避免残留进程与下一次重试叠加。
	seeMaskNoCloseProcess = 0x00000040
)

// shellExecuteInfo 对应 Win32 SHELLEXECUTEINFOW，用于以 runas 动词请求 UAC 提权。
type shellExecuteInfo struct {
	CbSize       uint32
	fMask        uint32
	Hwnd         windows.Handle
	LpVerb       *uint16
	LpFile       *uint16
	LpParameters *uint16
	LpDirectory  *uint16
	ShowCmd      int32
	HInstApp     windows.Handle
	LpIDList     uintptr
	LpClass      *uint16
	HKeyClass    windows.Handle
	DwHotKey     uint32
	HIcon        windows.Handle
	HProcess     windows.Handle
}

var procShellExecuteExW = windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")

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
# 提权启动的控制台会忽略 ShellExecuteEx 的 SW_HIDE，这里显式隐藏窗口，避免界面停留在蓝色 PowerShell。
try {
    if (-not ('AntUpdateNative.Win32' -as [type])) {
        Add-Type -Namespace AntUpdateNative -Name Win32 -MemberDefinition '[DllImport("kernel32.dll")] public static extern IntPtr GetConsoleWindow(); [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr hWnd, int nCmdShow);' -ErrorAction Stop
    }
    $consoleHandle = [AntUpdateNative.Win32]::GetConsoleWindow()
    if ($consoleHandle -ne [IntPtr]::Zero) { [void][AntUpdateNative.Win32]::ShowWindow($consoleHandle, 0) }
} catch {}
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
        # 非 0 退出码属于确定性失败（残留进程/权限/凭据迁移等），继续重试只会重复启动安装器。
        Write-Log "silent install aborted with exit=$($proc.ExitCode), stop retrying"
        break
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
    $relaunchStarted = $false
    try {
        $principal = New-Object Security.Principal.WindowsPrincipal([Security.Principal.WindowsIdentity]::GetCurrent())
        if ($principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
            # 提权进程直接拉起会让新版本一直以管理员身份运行；先经 explorer 交回普通用户桌面，失败再回退直接启动。
            $explorerArgs = '"' + $RelaunchPath + '"'
            Start-Process -FilePath "explorer.exe" -ArgumentList $explorerArgs -ErrorAction Stop
            Start-Sleep -Seconds 2
            $relaunchName = [System.IO.Path]::GetFileNameWithoutExtension($RelaunchPath)
            if (Get-Process -Name $relaunchName -ErrorAction SilentlyContinue) {
                $relaunchStarted = $true
                Write-Log "application relaunch requested via explorer (non-elevated): $RelaunchPath"
            } else {
                Write-Log "explorer relaunch did not start process, falling back to direct start"
            }
        }
    } catch {
        Write-Log "de-elevated relaunch failed: $($_.Exception.Message)"
    }
    if (-not $relaunchStarted) {
        try {
            Start-Process -FilePath $RelaunchPath -ErrorAction Stop
            Write-Log "application relaunched: $RelaunchPath"
        } catch {
            Write-Log "relaunch failed: $($_.Exception.Message)"
        }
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
	psArgs := []string{
		"-NoProfile",
		"-WindowStyle", "Hidden",
		"-ExecutionPolicy", "Bypass",
		"-File", scriptPath,
		strconv.Itoa(pending.PID),
		pending.InstallerPath,
		relaunchPath,
	}

	// 安装目录需要管理员权限（机器级旧安装 / 受保护目录），而当前应用不是管理员身份时，
	// 以 UAC 提权启动等待脚本。这样安装器也继承管理员令牌，能关闭以管理员权限运行的旧进程、
	// 写入 Program Files，且不会因权限不足在静默安装时弹 MessageBox 阻塞。
	if needsElevatedUpdateWaiter(relaunchPath) {
		handle, err := startElevatedUpdateWaiter(psArgs)
		if err != nil {
			_ = os.Remove(scriptPath)
			return err
		}
		if err := waitUpdateWaiterLog(logPath, updateWaiterElevatedReadyTimeout); err != nil {
			terminateUpdateWaiter(handle)
			if handle != 0 {
				_ = windows.CloseHandle(handle)
			}
			_ = os.Remove(scriptPath)
			return err
		}
		if handle != 0 {
			_ = windows.CloseHandle(handle)
		}
		return nil
	}

	cmd := exec.Command("powershell.exe", psArgs...)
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

// isCurrentProcessElevated 判断当前进程是否已拿到管理员令牌。
func isCurrentProcessElevated() bool {
	return windows.GetCurrentProcessToken().IsElevated()
}

// needsElevatedUpdateWaiter 判断更新等待脚本是否需要 UAC 提权。
// 用户级安装（如 %LOCALAPPDATA%\Programs）不需要管理员，避免每次更新都弹 UAC；
// 机器级安装（HKLM 卸载记录指向安装目录）或安装目录不可写时必须提权。
func needsElevatedUpdateWaiter(relaunchPath string) bool {
	if isCurrentProcessElevated() || strings.TrimSpace(relaunchPath) == "" {
		return false
	}
	installDir := filepath.Dir(relaunchPath)
	if machineInstallLocationMatches(installDir) {
		return true
	}
	probe := filepath.Join(installDir, ".ant-browser-update-probe")
	file, err := os.OpenFile(probe, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return true
	}
	_ = file.Close()
	_ = os.Remove(probe)
	return false
}

// machineInstallLocationMatches 读取 HKLM 卸载键，判断安装目录是否为机器级旧安装。
// 安装器是 32 位 NSIS，机器级安装记录写在 WOW6432Node（32 位视图）；
// 64 位 Go 进程默认只读 64 位视图会漏判，因此两种视图都要检查。
func machineInstallLocationMatches(installDir string) bool {
	target := strings.TrimRight(strings.TrimSpace(installDir), `\`)
	if target == "" {
		return false
	}
	for _, view := range []uint32{windows.KEY_WOW64_32KEY, windows.KEY_WOW64_64KEY} {
		location, ok := readMachineInstallLocation(view)
		if ok && location != "" && strings.EqualFold(location, target) {
			return true
		}
	}
	return false
}

func readMachineInstallLocation(registryView uint32) (string, bool) {
	const uninstallKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\AntBrowser`
	subKey, err := windows.UTF16PtrFromString(uninstallKey)
	if err != nil {
		return "", false
	}
	var key windows.Handle
	if err := windows.RegOpenKeyEx(windows.HKEY_LOCAL_MACHINE, subKey, 0, windows.KEY_READ|registryView, &key); err != nil {
		return "", false
	}
	defer windows.RegCloseKey(key)

	name, err := windows.UTF16PtrFromString("InstallLocation")
	if err != nil {
		return "", false
	}
	var buffer [1024]uint16
	size := uint32(len(buffer)) * 2
	var valueType uint32
	if err := windows.RegQueryValueEx(key, name, nil, &valueType, (*byte)(unsafe.Pointer(&buffer[0])), &size); err != nil {
		return "", false
	}
	return strings.TrimRight(strings.TrimSpace(windows.UTF16ToString(buffer[:])), `\`), true
}

// startElevatedUpdateWaiter 以 runas 动词请求 UAC 提权启动等待脚本。
// ShellExecuteEx 会等待 UAC 授权完成：用户点“是”后返回并已拉起提权进程；
// 用户取消或权限不足时返回明确错误，调用方据此取消退出安装。
func startElevatedUpdateWaiter(psArgs []string) (windows.Handle, error) {
	verb, err := windows.UTF16PtrFromString("runas")
	if err != nil {
		return 0, err
	}
	file, err := windows.UTF16PtrFromString("powershell.exe")
	if err != nil {
		return 0, err
	}
	params, err := windows.UTF16PtrFromString(joinWindowsCommandLine(psArgs))
	if err != nil {
		return 0, err
	}
	info := &shellExecuteInfo{
		CbSize:       uint32(unsafe.Sizeof(shellExecuteInfo{})),
		fMask:        seeMaskNoCloseProcess,
		LpVerb:       verb,
		LpFile:       file,
		LpParameters: params,
		ShowCmd:      windows.SW_HIDE,
	}
	result, _, callErr := procShellExecuteExW.Call(uintptr(unsafe.Pointer(info)))
	if result == 0 {
		if callErr == errorCancelled {
			return 0, fmt.Errorf("自动更新需要管理员权限以关闭旧进程并完成安装，已取消 UAC 授权；请重试或手动以管理员身份运行安装包")
		}
		return 0, fmt.Errorf("请求管理员权限启动安装等待脚本失败: %w", callErr)
	}
	return windows.Handle(info.HProcess), nil
}

// terminateUpdateWaiter 回收未就绪的提权等待脚本，避免超时后残留进程在用户重试时叠加。
func terminateUpdateWaiter(handle windows.Handle) {
	if handle == 0 {
		return
	}
	_ = windows.TerminateProcess(handle, 1)
}

// joinWindowsCommandLine 按 Windows 命令行转义规则拼接参数，避免带空格路径被截断。
func joinWindowsCommandLine(args []string) string {
	quoted := make([]string, 0, len(args))
	for _, arg := range args {
		quoted = append(quoted, quoteWindowsArg(arg))
	}
	return strings.Join(quoted, " ")
}

func quoteWindowsArg(value string) string {
	if value == "" {
		return `""`
	}
	if !strings.ContainsAny(value, " \t\"") {
		return value
	}
	var builder strings.Builder
	builder.WriteByte('"')
	backslashes := 0
	for _, char := range value {
		switch char {
		case '\\':
			backslashes++
		case '"':
			builder.WriteString(strings.Repeat(`\`, backslashes*2+1))
			builder.WriteByte('"')
			backslashes = 0
		default:
			builder.WriteString(strings.Repeat(`\`, backslashes))
			backslashes = 0
			builder.WriteRune(char)
		}
	}
	builder.WriteString(strings.Repeat(`\`, backslashes*2))
	builder.WriteByte('"')
	return builder.String()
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

// waitUpdateWaiterLog 仅轮询就绪日志。提权启动的脚本没有关联的 exec.Cmd，
// 而 ShellExecuteEx 成功即表示 UAC 已通过、进程已创建，因此按日志放行即可。
func waitUpdateWaiterLog(logPath string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		if data, err := os.ReadFile(logPath); err == nil && strings.Contains(string(data), "waiter started") {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("安装等待脚本未能启动，已取消退出安装；请重试或手动以管理员身份运行安装包")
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
