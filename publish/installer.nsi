; Ant Browser NSIS Installer Script
; Usage: makensis /DVERSION=1.9.5 /DSTAGINGDIR=C:\path\to\staging installer.nsi

Unicode True

; 压缩器必须在任何数据/插件数据写入之前设置（nsExec 等插件数据会在解析调用时写入）。
!ifdef BESTCOMPRESSION
  SetCompressor /SOLID lzma
!else
  SetCompressor lzma
!endif

!ifndef VERSION
  !define VERSION "1.9.5"
!endif
!ifndef STAGINGDIR
  !define STAGINGDIR "..\publish\staging"
!endif

!define PRODUCT_NAME    "Ant Browser"
!define PRODUCT_EXE     "ant-chrome.exe"
!define PRODUCT_ICON    "AntBrowser.ico"
!define UNINSTALL_KEY   "Software\Microsoft\Windows\CurrentVersion\Uninstall\AntBrowser"
; 新用户默认装到当前用户目录：免管理员、目录可写，data 不会再落到 Program Files。
!define INSTALL_DIR_USER    "$LOCALAPPDATA\Programs\Ant Browser"
; 历史版本默认位置，仅用于识别老用户并沿用其安装路径。
!define INSTALL_DIR_LEGACY  "$PROGRAMFILES64\Ant Browser"
!define ELEVATE_FLAG_INSTALL   "$TEMP\ant-browser-elevating.flag"
; 提权重启标记通过命令行参数传递，不再写 %TEMP% 标记文件：
; 标记文件在用户取消 UAC 或跨账户提权（%TEMP% 不同）时会残留，导致下一次运行误报权限错误。
!define ELEVATION_MARKER      "/ANT_ELEVATED"
!define ELEVATE_FLAG_UNINSTALL "$TEMP\ant-browser-uninstalling.flag"
!define POWERSHELL_EXE  "$SYSDIR\WindowsPowerShell\v1.0\powershell.exe"

!include "MUI2.nsh"
!include "LogicLib.nsh"
!include "FileFunc.nsh"

!macro WriteCloseProcessScript HANDLE
  FileWrite ${HANDLE} "param([string]$$InstallDir, [string]$$ExcludePath, [string]$$ResultFile, [int]$$WaitMs, [switch]$$ForceKill)$\r$\n"
  FileWrite ${HANDLE} "$$ErrorActionPreference = 'SilentlyContinue'$\r$\n"
  FileWrite ${HANDLE} "function Write-Result([string]$$Text) {$\r$\n"
  FileWrite ${HANDLE} "  if (-not [string]::IsNullOrWhiteSpace($$ResultFile)) { [System.IO.File]::WriteAllText($$ResultFile, $$Text, [System.Text.Encoding]::ASCII) }$\r$\n"
  FileWrite ${HANDLE} "}$\r$\n"
  FileWrite ${HANDLE} "if ([string]::IsNullOrWhiteSpace($$InstallDir) -or -not (Test-Path -LiteralPath $$InstallDir)) { exit 0 }$\r$\n"
  FileWrite ${HANDLE} "$$root = [System.IO.Path]::GetFullPath($$InstallDir).TrimEnd('\') + '\'$\r$\n"
  FileWrite ${HANDLE} "$$excludes = @()$\r$\n"
  FileWrite ${HANDLE} "if (-not [string]::IsNullOrWhiteSpace($$ExcludePath)) {$\r$\n"
  FileWrite ${HANDLE} "  $$excludes = @($$ExcludePath -split ';' | Where-Object { -not [string]::IsNullOrWhiteSpace($$_) } | ForEach-Object { [System.IO.Path]::GetFullPath($$_) })$\r$\n"
  FileWrite ${HANDLE} "}$\r$\n"
  FileWrite ${HANDLE} "function Test-Excluded([string]$$Path) {$\r$\n"
  FileWrite ${HANDLE} "  foreach ($$ex in $$excludes) { if ($$Path.Equals($$ex, [System.StringComparison]::OrdinalIgnoreCase)) { return $$true } }$\r$\n"
  FileWrite ${HANDLE} "  return $$false$\r$\n"
  FileWrite ${HANDLE} "}$\r$\n"
  FileWrite ${HANDLE} "$$coreNames = @('xray.exe', 'sing-box.exe', 'mihomo.exe', 'clash.exe')$\r$\n"
  FileWrite ${HANDLE} "function Get-AntBrowserProcesses {$\r$\n"
  FileWrite ${HANDLE} "  @(Get-CimInstance Win32_Process | Where-Object {$\r$\n"
  FileWrite ${HANDLE} "    $$_.ExecutablePath -and $$_.ExecutablePath.StartsWith($$root, [System.StringComparison]::OrdinalIgnoreCase) -and -not (Test-Excluded $$_.ExecutablePath)$\r$\n"
  FileWrite ${HANDLE} "  })$\r$\n"
  FileWrite ${HANDLE} "}$\r$\n"
  FileWrite ${HANDLE} "$$procs = @(Get-AntBrowserProcesses)$\r$\n"
  FileWrite ${HANDLE} "if (-not $$procs -or $$procs.Count -eq 0) { exit 0 }$\r$\n"
  FileWrite ${HANDLE} "$$coreProcs = @($$procs | Where-Object { $$coreNames -contains $$_.Name.ToLowerInvariant() })$\r$\n"
  FileWrite ${HANDLE} "foreach ($$proc in $$coreProcs) { Stop-Process -Id $$proc.ProcessId -Force -ErrorAction SilentlyContinue }$\r$\n"
  FileWrite ${HANDLE} "if ($$WaitMs -lt 0) { $$WaitMs = 0 }$\r$\n"
  FileWrite ${HANDLE} "$$waited = 0$\r$\n"
  FileWrite ${HANDLE} "while ($$true) {$\r$\n"
  FileWrite ${HANDLE} "  $$left = @(Get-AntBrowserProcesses)$\r$\n"
  FileWrite ${HANDLE} "  if (-not $$left -or $$left.Count -eq 0) { exit 0 }$\r$\n"
  FileWrite ${HANDLE} "  if ($$waited -ge $$WaitMs) { break }$\r$\n"
  FileWrite ${HANDLE} "  Start-Sleep -Milliseconds 400$\r$\n"
  FileWrite ${HANDLE} "  $$waited += 400$\r$\n"
  FileWrite ${HANDLE} "}$\r$\n"
  FileWrite ${HANDLE} "if ($$ForceKill) {$\r$\n"
  FileWrite ${HANDLE} "  foreach ($$proc in $$left) { Stop-Process -Id $$proc.ProcessId -Force -ErrorAction SilentlyContinue }$\r$\n"
  FileWrite ${HANDLE} "  $$waited = 0$\r$\n"
  FileWrite ${HANDLE} "  while ($$true) {$\r$\n"
  FileWrite ${HANDLE} "    Start-Sleep -Milliseconds 400$\r$\n"
  FileWrite ${HANDLE} "    $$left = @(Get-AntBrowserProcesses)$\r$\n"
  FileWrite ${HANDLE} "    if (-not $$left -or $$left.Count -eq 0) { exit 0 }$\r$\n"
  FileWrite ${HANDLE} "    $$waited += 400$\r$\n"
  FileWrite ${HANDLE} "    if ($$waited -ge 4000) { break }$\r$\n"
  FileWrite ${HANDLE} "  }$\r$\n"
  FileWrite ${HANDLE} "}$\r$\n"
  FileWrite ${HANDLE} "$$names = @($$left | Group-Object -Property Name | ForEach-Object { $$_.Name + ' x' + $$_.Count })$\r$\n"
  FileWrite ${HANDLE} "Write-Result ($$names -join ', ')$\r$\n"
  FileWrite ${HANDLE} "exit 1$\r$\n"
!macroend

; 强制结束安装目录中的运行进程（$2 接收退出码，0 表示已清空）
!macro ForceCloseInstalledProcesses EXCLUDE
  GetTempFileName $0
  Delete $0
  StrCpy $0 "$0.ps1"
  FileOpen $1 $0 w
  !insertmacro WriteCloseProcessScript $1
  FileClose $1
  GetTempFileName $3
  Delete $3
  DetailPrint "正在强制结束安装目录中的运行进程: $INSTDIR"
  nsExec::ExecToLog '"${POWERSHELL_EXE}" -NoProfile -ExecutionPolicy Bypass -File "$0" -InstallDir "$INSTDIR" -ExcludePath "${EXCLUDE}" -ResultFile "$3" -WaitMs 4000 -ForceKill'
  Pop $2
  Delete $0
  Delete $3
!macroend

; 读取残留进程检测结果到 $9（$3 为结果文件路径）
!macro ReadRunningProcesses
  StrCpy $9 ""
  IfFileExists "$3" 0 read_done
  ClearErrors
  FileOpen $5 "$3" r
  IfErrors read_done
  FileRead $5 $9
  FileClose $5
read_done:
!macroend

Function CloseInstalledProcesses
  IfFileExists "$INSTDIR" 0 done

retry_powershell:
  IfFileExists "${POWERSHELL_EXE}" 0 fallback_taskkill

  GetTempFileName $0
  Delete $0
  StrCpy $0 "$0.ps1"
  FileOpen $1 $0 w
  !insertmacro WriteCloseProcessScript $1
  FileClose $1
  GetTempFileName $3
  Delete $3

  DetailPrint "检查安装目录中的运行进程: $INSTDIR"
  ; $EXEPATH 是安装器自身路径：用户把安装包放在安装目录内运行时，
  ; 不能把自己误判成“仍在运行的旧进程”。$3 接收残留进程清单。
  nsExec::ExecToLog '"${POWERSHELL_EXE}" -NoProfile -ExecutionPolicy Bypass -File "$0" -InstallDir "$INSTDIR" -ExcludePath "$EXEPATH" -ResultFile "$3" -WaitMs 4000'
  Pop $2
  Delete $0

  ${If} $2 == 0
    Delete $3
    Goto done
  ${EndIf}

  !insertmacro ReadRunningProcesses
  Delete $3
  ${If} "$9" == ""
    StrCpy $9 "（未能获取进程详情）"
  ${EndIf}
  IfSilent silent_install_abort
  MessageBox MB_YESNOCANCEL|MB_ICONEXCLAMATION "检测到安装目录中仍有运行进程：$9$\r$\n$\r$\n点击“是”强制结束这些进程并继续安装（可能丢失未保存的数据）；点击“否”手动退出后重新检查；点击“取消”终止本次安装。" IDYES force_install IDNO retry_powershell
  Goto install_abort

force_install:
  !insertmacro ForceCloseInstalledProcesses "$EXEPATH"
  ${If} $2 == 0
    Goto done
  ${EndIf}
  MessageBox MB_RETRYCANCEL|MB_ICONSTOP "强制结束后仍有进程无法退出，请手动关闭后重试。" IDRETRY retry_powershell IDCANCEL install_abort

silent_install_abort:
  Abort "安装已取消：安装目录中仍有运行进程（$9）。"

install_abort:
  Abort "安装已取消：安装目录中的旧进程仍未退出。"

fallback_taskkill:
  IfSilent silent_fallback_abort
  MessageBox MB_OK|MB_ICONSTOP "无法安全检查安装目录中的运行进程。为避免强制中断，安装已取消。"
  Abort "安装已取消：无法安全检查安装目录中的运行进程。"

silent_fallback_abort:
  Abort "安装已取消：无法安全检查安装目录中的运行进程。"

done:
FunctionEnd

Function un.CloseInstalledProcesses
  IfFileExists "$INSTDIR" 0 done

retry_powershell:
  IfFileExists "${POWERSHELL_EXE}" 0 fallback_taskkill

  GetTempFileName $0
  Delete $0
  StrCpy $0 "$0.ps1"
  FileOpen $1 $0 w
  !insertmacro WriteCloseProcessScript $1
  FileClose $1
  GetTempFileName $3
  Delete $3

  DetailPrint "检查安装目录中的运行进程: $INSTDIR"
  ; $EXEPATH 是卸载器自身路径，避免把自己误判成残留进程。
  nsExec::ExecToLog '"${POWERSHELL_EXE}" -NoProfile -ExecutionPolicy Bypass -File "$0" -InstallDir "$INSTDIR" -ExcludePath "$INSTDIR\Uninstall.exe;$EXEPATH" -ResultFile "$3" -WaitMs 4000'
  Pop $2
  Delete $0

  ${If} $2 == 0
    Delete $3
    Goto done
  ${EndIf}

  !insertmacro ReadRunningProcesses
  Delete $3
  ${If} "$9" == ""
    StrCpy $9 "（未能获取进程详情）"
  ${EndIf}
  IfSilent silent_uninstall_abort
  MessageBox MB_YESNOCANCEL|MB_ICONEXCLAMATION "检测到安装目录中仍有运行进程：$9$\r$\n$\r$\n点击“是”强制结束这些进程并继续卸载（可能丢失未保存的数据）；点击“否”手动退出后重新检查；点击“取消”终止本次卸载。" IDYES force_uninstall IDNO retry_powershell
  Goto uninstall_abort

force_uninstall:
  !insertmacro ForceCloseInstalledProcesses "$INSTDIR\Uninstall.exe;$EXEPATH"
  ${If} $2 == 0
    Goto done
  ${EndIf}
  MessageBox MB_RETRYCANCEL|MB_ICONSTOP "强制结束后仍有进程无法退出，请手动关闭后重试。" IDRETRY retry_powershell IDCANCEL uninstall_abort

silent_uninstall_abort:
  Abort "卸载已取消：安装目录中仍有运行进程（$9）。"

uninstall_abort:
  Abort "卸载已取消：安装目录中的旧进程仍未退出。"

fallback_taskkill:
  MessageBox MB_OK|MB_ICONSTOP "无法安全检查安装目录中的运行进程。为避免强制中断，卸载已取消。"
  Abort "卸载已取消：无法安全检查安装目录中的运行进程。"

done:
FunctionEnd

Function RegisterDiagnosticsWatcher
  IfFileExists "$INSTDIR\data\diagnostics\install-ant-chrome-diagnostics-watcher.ps1" 0 done
  DetailPrint "Registering read-only diagnostics watcher"
  nsExec::ExecToLog '"${POWERSHELL_EXE}" -NoProfile -ExecutionPolicy Bypass -File "$INSTDIR\data\diagnostics\install-ant-chrome-diagnostics-watcher.ps1" -InstallDir "$INSTDIR"'
  Pop $0
  ${If} $0 == 0
    DetailPrint "Diagnostics watcher registered"
  ${Else}
    DetailPrint "Warning: diagnostics watcher registration failed"
  ${EndIf}
done:
FunctionEnd

Function un.UnregisterDiagnosticsWatcher
  IfFileExists "$INSTDIR\data\diagnostics\install-ant-chrome-diagnostics-watcher.ps1" 0 done
  DetailPrint "Removing read-only diagnostics watcher"
  nsExec::ExecToLog '"${POWERSHELL_EXE}" -NoProfile -ExecutionPolicy Bypass -File "$INSTDIR\data\diagnostics\install-ant-chrome-diagnostics-watcher.ps1" -InstallDir "$INSTDIR" -Uninstall'
  Pop $0
done:
FunctionEnd

Function PreserveLegacyBackupLocalConfig
  StrCpy $4 "$INSTDIR"
  ReadRegStr $3 HKLM "${UNINSTALL_KEY}" "InstallLocation"
  ${If} "$3" != ""
    IfFileExists "$3\backup.local.yaml" 0 legacy_use_current_install
    StrCpy $4 "$3"
  ${EndIf}

legacy_use_current_install:
  IfFileExists "$APPDATA\${PRODUCT_NAME}\backup.local.yaml" legacy_done
  IfFileExists "$4\backup.local.yaml" 0 legacy_done

  ClearErrors
  CreateDirectory "$APPDATA\${PRODUCT_NAME}"
  IfErrors legacy_failed
  DetailPrint "Preserving legacy backup credentials"
  ClearErrors
  CopyFiles /SILENT "$4\backup.local.yaml" "$APPDATA\${PRODUCT_NAME}"
  IfErrors legacy_failed
  Goto legacy_done

legacy_failed:
  IfSilent legacy_failed_silent
  MessageBox MB_ICONSTOP|MB_OK "Could not preserve the legacy backup credentials. Installation is cancelled to prevent OpenList / S3 Token loss."
legacy_failed_silent:
  Abort "Installation cancelled: legacy backup credential migration failed."

legacy_done:
FunctionEnd

Function un.PreserveLegacyBackupLocalConfig
  IfFileExists "$INSTDIR\backup.local.yaml" 0 done
  IfFileExists "$APPDATA\${PRODUCT_NAME}\backup.local.yaml" done

  ClearErrors
  CreateDirectory "$APPDATA\${PRODUCT_NAME}"
  IfErrors preserve_failed

  DetailPrint "迁移旧版本地备份凭据到 $APPDATA\${PRODUCT_NAME}"
  ClearErrors
  CopyFiles "$INSTDIR\backup.local.yaml" "$APPDATA\${PRODUCT_NAME}\"
  IfErrors preserve_failed
  Goto done

preserve_failed:
  IfSilent preserve_failed_silent
  MessageBox MB_ICONSTOP|MB_OK "无法保存旧版本地备份凭据：$APPDATA\${PRODUCT_NAME}\backup.local.yaml。为避免 OpenList / S3 Token 丢失，卸载已取消。请检查该目录权限后重试。"
preserve_failed_silent:
  Abort "卸载已取消：旧版本地备份凭据迁移失败。"

done:
FunctionEnd

Var InstallScope
Var ElevationAttempted
Var NeedElevation

; .onInit：老用户沿用原安装路径（机器级，需要管理员）；新用户装到当前用户目录（免 UAC）。
Function .onInit
  StrCpy $InstallScope "user"
  StrCpy $ElevationAttempted ""
  ; 清理旧版本遗留的临时标记（仅兼容历史版本，新流程不再使用）
  Delete "${ELEVATE_FLAG_INSTALL}"
  ; 提权重启实例的参数以 /ANT_ELEVATED 开头；用它识别本轮是否为提权重启
  ${GetParameters} $4
  StrCpy $5 $4 13
  ${If} $5 == "${ELEVATION_MARKER}"
    StrCpy $ElevationAttempted "1"
  ${EndIf}

  ; 1) 机器级旧安装：HKLM 注册记录，或注册表丢失但 Program Files 下确有真实数据
  ReadRegStr $0 HKLM "${UNINSTALL_KEY}" "InstallLocation"
  ${If} $0 == ""
    ${If} ${FileExists} "${INSTALL_DIR_LEGACY}\data\app.db"
      StrCpy $0 "${INSTALL_DIR_LEGACY}"
    ${EndIf}
  ${EndIf}

  ${If} $0 != ""
    StrCpy $InstallScope "machine"
    StrCpy $INSTDIR "$0"
    Call EnsureElevatedForInstall
    Return
  ${EndIf}

  ; 2) 用户级旧安装（本方案升级过）：沿用其路径
  ReadRegStr $1 HKCU "${UNINSTALL_KEY}" "InstallLocation"
  ${If} $1 != ""
    StrCpy $INSTDIR "$1"
  ${Else}
    StrCpy $INSTDIR "${INSTALL_DIR_USER}"
  ${EndIf}
FunctionEnd

; 机器级安装/升级必须提权：已提权直接返回；用户取消 UAC 则中止并提示，不会改动任何文件。
Function EnsureElevatedForInstall
  ClearErrors
  WriteRegStr HKLM "Software\AntBrowserElevationProbe" "probe" "1"
  IfErrors elevationRequired
  DeleteRegKey HKLM "Software\AntBrowserElevationProbe"
  Return

elevationRequired:
  ${If} $ElevationAttempted == "1"
    ; 提权重启实例仍未拿到管理员令牌（例如标准账户未授权），本次明确中止，不再循环拉起。
    Call ReportInstallElevationFailure
    Return
  ${EndIf}

  ; 保留启动参数（尤其是 /S 静默标志）：自动更新会以 /S 拉起安装包，
  ; 若提权重启时丢掉参数，提权后的实例就会变成可见安装向导并阻塞等待用户操作。
  ${GetParameters} $3
  StrCpy $4 "${ELEVATION_MARKER}"
  ${If} $3 != ""
    StrCpy $4 "${ELEVATION_MARKER} $3"
  ${EndIf}
  ClearErrors
  ExecShell "runas" "$EXEPATH" "$4"
  IfErrors elevation_launch_failed
  Quit

elevation_launch_failed:
  ; UAC 被取消或提权启动失败：直接返回非 0 退出码，不写任何标记，下一次运行会重新请求 UAC
  SetErrorLevel 2
  Quit
FunctionEnd

Function ReportInstallElevationFailure
  IfSilent report_install_elevation_silent
  MessageBox MB_ICONSTOP|MB_OK "升级旧版本安装需要管理员权限。$\r$\n$\r$\n请右键安装程序选择“以管理员身份运行”，或在 UAC 提示中选择管理员账户。"
  Quit

report_install_elevation_silent:
  SetErrorLevel 2
  Quit
FunctionEnd

; 仅在受保护或不可写目录时警告：默认的用户目录不触发，避免打扰新用户。
Function WarnInstallDir
  StrCpy $0 "$INSTDIR"

  StrLen $1 "$PROGRAMFILES64"
  ${If} $1 > 0
    StrCpy $2 "$0" $1
    ${If} "$2" == "$PROGRAMFILES64"
      Goto warn_dir
    ${EndIf}
  ${EndIf}

  StrLen $1 "$PROGRAMFILES"
  ${If} $1 > 0
    StrCpy $2 "$0" $1
    ${If} "$2" == "$PROGRAMFILES"
      Goto warn_dir
    ${EndIf}
  ${EndIf}

  StrLen $1 "$PROGRAMFILES32"
  ${If} $1 > 0
    StrCpy $2 "$0" $1
    ${If} "$2" == "$PROGRAMFILES32"
      Goto warn_dir
    ${EndIf}
  ${EndIf}

  ; 目标父目录不可写（普通权限建不了目录）同样警告。
  ; 先创建父目录：$LOCALAPPDATA\Programs 在个别系统上不存在，直接探测会误报。
  ${GetParent} "$0" $3
  CreateDirectory "$3"
  ClearErrors
  FileOpen $4 "$3\.ant-browser-write-probe" w
  ${If} ${Errors}
    Goto warn_dir
  ${EndIf}
  FileClose $4
  Delete "$3\.ant-browser-write-probe"

  Return

warn_dir:
  MessageBox MB_ICONEXCLAMATION|MB_OKCANCEL|MB_DEFBUTTON2 "当前安装目录位于受权限保护的位置，或当前用户对它没有写权限。$\r$\n$\r$\nAnt Browser 会在安装目录写入 data、浏览器实例和运行时文件；普通权限运行时可能写入失败，导致再次启动闪退或浏览器实例启动失败。$\r$\n$\r$\n建议使用默认目录（当前用户目录，无需管理员），或改为 D:\software\Ant Browser 这类可写目录。$\r$\n$\r$\n点击“确定”继续安装到当前目录，点击“取消”返回修改安装路径。" IDOK continue_install IDCANCEL cancel_install

continue_install:
  Return

cancel_install:
  Abort
FunctionEnd

Name "${PRODUCT_NAME} ${VERSION}"
OutFile "..\publish\output\AntBrowser-Setup-${VERSION}.exe"
InstallDir "${INSTALL_DIR_USER}"
RequestExecutionLevel user

!define MUI_ICON "..\build\windows\icon.ico"
!define MUI_UNICON "..\build\windows\icon.ico"

!insertmacro MUI_PAGE_WELCOME
!define MUI_DIRECTORYPAGE_TEXT_TOP "默认安装到当前用户目录（推荐，无需管理员权限，数据也会写在这里）。如需自定义，可直接修改为 D:\software\Ant Browser 这类可写目录；不建议选 Program Files，否则普通权限运行时可能无法写入数据。$\r$\n$\r$\n如果之前已安装过（含便携版解压目录），请手动选择原安装目录，这样原有实例与配置会继续沿用。"
!define MUI_DIRECTORYPAGE_TEXT_DESTINATION "安装目录（默认当前用户目录）"
!define MUI_PAGE_CUSTOMFUNCTION_LEAVE WarnInstallDir
!insertmacro MUI_PAGE_DIRECTORY
!define MUI_COMPONENTSPAGE_SMALLDESC
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_RUN "$INSTDIR\${PRODUCT_EXE}"
!define MUI_FINISHPAGE_RUN_TEXT "Launch Ant Browser"
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "SimpChinese"

Section "Ant Browser (required)" SecMain
  SectionIn RO
  ; 机器级老用户保持“所有用户”的开始菜单与注册表；新用户写当前用户，不需要管理员。
  ${If} $InstallScope == "machine"
    SetShellVarContext all
  ${Else}
    SetShellVarContext current
  ${EndIf}
  Call CloseInstalledProcesses
  Call PreserveLegacyBackupLocalConfig
  SetOutPath "$INSTDIR"
  File "${STAGINGDIR}\${PRODUCT_EXE}"
  File /oname=${PRODUCT_ICON} "..\build\windows\icon.ico"
!if /FileExists "${STAGINGDIR}\config.yaml"
  IfFileExists "$INSTDIR\config.yaml" +2 0
    File "${STAGINGDIR}\config.yaml"
!else
  !echo "Warning: ${STAGINGDIR}\\config.yaml not found, installer will use runtime defaults."
!endif
!if /FileExists "${STAGINGDIR}\chrome\*"
  SetOutPath "$INSTDIR\chrome"
  File /r "${STAGINGDIR}\chrome\*"
  SetOutPath "$INSTDIR"
!endif
  CreateDirectory "$INSTDIR\data"
  SetOutPath "$INSTDIR\data\diagnostics"
  File /r "${STAGINGDIR}\data\diagnostics\*"
!if /FileExists "${STAGINGDIR}\skills\*"
  SetOutPath "$INSTDIR\skills"
  File /r "${STAGINGDIR}\skills\*"
!endif
  SetOutPath "$INSTDIR"
  ${If} $InstallScope == "machine"
    WriteRegStr HKLM "${UNINSTALL_KEY}" "DisplayName"     "${PRODUCT_NAME}"
    WriteRegStr HKLM "${UNINSTALL_KEY}" "DisplayVersion"  "${VERSION}"
    WriteRegStr HKLM "${UNINSTALL_KEY}" "Publisher"       "Ant Chrome Team"
    WriteRegStr HKLM "${UNINSTALL_KEY}" "InstallLocation" "$INSTDIR"
    WriteRegStr HKLM "${UNINSTALL_KEY}" "UninstallString" "$INSTDIR\Uninstall.exe"
    WriteRegStr HKLM "${UNINSTALL_KEY}" "DisplayIcon"     "$INSTDIR\${PRODUCT_ICON}"
    WriteRegStr HKLM "${UNINSTALL_KEY}" "NoModify"        "1"
    WriteRegStr HKLM "${UNINSTALL_KEY}" "NoRepair"        "1"
  ${Else}
    WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayName"     "${PRODUCT_NAME}"
    WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayVersion"  "${VERSION}"
    WriteRegStr HKCU "${UNINSTALL_KEY}" "Publisher"       "Ant Chrome Team"
    WriteRegStr HKCU "${UNINSTALL_KEY}" "InstallLocation" "$INSTDIR"
    WriteRegStr HKCU "${UNINSTALL_KEY}" "UninstallString" "$INSTDIR\Uninstall.exe"
    WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayIcon"     "$INSTDIR\${PRODUCT_ICON}"
    WriteRegStr HKCU "${UNINSTALL_KEY}" "NoModify"        "1"
    WriteRegStr HKCU "${UNINSTALL_KEY}" "NoRepair"        "1"
  ${EndIf}
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  ; 诊断看护注册的是系统级计划任务，需要管理员；用户级安装跳过，不影响主功能。
  ${If} $InstallScope == "machine"
    Call RegisterDiagnosticsWatcher
  ${Else}
    DetailPrint "用户级安装：跳过系统级诊断看护注册（需要管理员权限）"
  ${EndIf}
  CreateDirectory "$SMPROGRAMS\${PRODUCT_NAME}"
  CreateShortcut "$SMPROGRAMS\${PRODUCT_NAME}\${PRODUCT_NAME}.lnk" "$INSTDIR\${PRODUCT_EXE}" "" "$INSTDIR\${PRODUCT_ICON}"
  CreateShortcut "$SMPROGRAMS\${PRODUCT_NAME}\Uninstall.lnk" "$INSTDIR\Uninstall.exe" "" "$INSTDIR\${PRODUCT_ICON}"
  Delete "${ELEVATE_FLAG_INSTALL}"
SectionEnd

Section "Proxy Runtime (xray / sing-box)" SecRuntime
  SectionIn RO
  SetOutPath "$INSTDIR\bin"
  File "${STAGINGDIR}\bin\xray.exe"
  File "${STAGINGDIR}\bin\sing-box.exe"
SectionEnd

Section /o "Desktop Shortcut" SecDesktop
  CreateShortcut "$DESKTOP\${PRODUCT_NAME}.lnk" "$INSTDIR\${PRODUCT_EXE}" "" "$INSTDIR\${PRODUCT_ICON}"
SectionEnd

!insertmacro MUI_FUNCTION_DESCRIPTION_BEGIN
  !insertmacro MUI_DESCRIPTION_TEXT ${SecMain}    "Ant Browser main program and default config (required)"
  !insertmacro MUI_DESCRIPTION_TEXT ${SecRuntime} "xray and sing-box proxy tools (vless/vmess/hysteria2)"
  !insertmacro MUI_DESCRIPTION_TEXT ${SecDesktop} "Create a shortcut on the desktop"
!insertmacro MUI_FUNCTION_DESCRIPTION_END

Section "Uninstall"
  ; 两种卸载需要管理员：文件在受保护目录（写探测失败），或旧版把卸载信息写在 HKLM。
  StrCpy $NeedElevation ""
  ReadRegStr $2 HKLM "${UNINSTALL_KEY}" "InstallLocation"
  ${If} $2 != ""
    StrCpy $NeedElevation "1"
  ${EndIf}
  ClearErrors
  FileOpen $0 "$INSTDIR\.uninstall-probe" w
  ${If} ${Errors}
    StrCpy $NeedElevation "1"
  ${Else}
    FileClose $0
    Delete "$INSTDIR\.uninstall-probe"
  ${EndIf}

  ${If} $NeedElevation == "1"
    ${If} ${FileExists} "${ELEVATE_FLAG_UNINSTALL}"
      Delete "${ELEVATE_FLAG_UNINSTALL}"
      MessageBox MB_ICONSTOP|MB_OK "卸载旧版本安装需要管理员权限。$\r$\n$\r$\n请右键 Uninstall.exe 选择“以管理员身份运行”，或在 UAC 提示中选择管理员账户。"
      Quit
    ${EndIf}
    FileOpen $1 "${ELEVATE_FLAG_UNINSTALL}" w
    FileClose $1
    ExecShell "runas" "$INSTDIR\Uninstall.exe"
    Quit
  ${EndIf}
  Delete "${ELEVATE_FLAG_UNINSTALL}"

  Call un.CloseInstalledProcesses
  Call un.UnregisterDiagnosticsWatcher
  Call un.PreserveLegacyBackupLocalConfig

  Delete /REBOOTOK "$INSTDIR\${PRODUCT_EXE}"
  Delete /REBOOTOK "$INSTDIR\${PRODUCT_ICON}"
  Delete /REBOOTOK "$INSTDIR\proxies.yaml"
  Delete /REBOOTOK "$INSTDIR\Uninstall.exe"
  RMDir /r /REBOOTOK "$INSTDIR\bin"
  RMDir /r /REBOOTOK "$INSTDIR\chrome"
  RMDir /r /REBOOTOK "$INSTDIR\skills\ant-browser-api"
  RMDir /REBOOTOK "$INSTDIR\skills"
  ; 快捷方式可能建在当前用户（新装）或所有用户（旧装），两边都清一遍。
  SetShellVarContext current
  Delete /REBOOTOK "$SMPROGRAMS\${PRODUCT_NAME}\${PRODUCT_NAME}.lnk"
  Delete /REBOOTOK "$SMPROGRAMS\${PRODUCT_NAME}\Uninstall.lnk"
  RMDir /REBOOTOK "$SMPROGRAMS\${PRODUCT_NAME}"
  Delete /REBOOTOK "$DESKTOP\${PRODUCT_NAME}.lnk"
  SetShellVarContext all
  Delete /REBOOTOK "$SMPROGRAMS\${PRODUCT_NAME}\${PRODUCT_NAME}.lnk"
  Delete /REBOOTOK "$SMPROGRAMS\${PRODUCT_NAME}\Uninstall.lnk"
  RMDir /REBOOTOK "$SMPROGRAMS\${PRODUCT_NAME}"
  Delete /REBOOTOK "$DESKTOP\${PRODUCT_NAME}.lnk"
  DeleteRegKey HKLM "${UNINSTALL_KEY}"
  DeleteRegKey HKCU "${UNINSTALL_KEY}"
  MessageBox MB_ICONQUESTION|MB_YESNO|MB_DEFBUTTON2 "是否彻底清理所有用户数据？$\r$\n$\r$\n选择“是”将删除 data 目录（含数据库/实例数据）以及安装目录残留文件。$\r$\n此操作不可恢复。" IDYES un_remove_all_data IDNO un_keep_user_data

un_remove_all_data:
  RMDir /r /REBOOTOK "$INSTDIR\data"
  RMDir /r /REBOOTOK "$INSTDIR\logs"
  RMDir /r /REBOOTOK "$INSTDIR"
  Goto un_done

un_keep_user_data:
  RMDir /REBOOTOK "$INSTDIR"
  Goto un_done

un_done:
  IfFileExists "$INSTDIR\." 0 +2
    MessageBox MB_ICONEXCLAMATION|MB_OK "检测到部分文件仍被占用，已标记为重启后自动删除。"
SectionEnd
