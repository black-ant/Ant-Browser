package backend

import (
	"ant-chrome/backend/internal/browser"
	"ant-chrome/backend/internal/logger"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type browserStartInput struct {
	ProfileID             string
	ExtraLaunchArgs       []string
	StartURLs             []string
	SkipDefaultStartURLs  bool
	PreferVisibleWindow   bool
	ForceDirectProxy      bool
	TemporaryProxyID      string
	TemporaryProxyConfig  string
	RejectExistingRuntime bool
	Silent                bool
}

type browserStartPlan struct {
	profile          *BrowserProfile
	chromeBinaryPath string
	userDataDir      string
	args             []string

	deferredStartTargets []string
	deferredStartNewTabs bool
	silent               bool
	effectiveProxy       string
	prewarmGroupName     string // 实例绑定代理所属实体分组名（用于分组级预热判断）
	prewarmVirtualGroupID string // 实例绑定的虚拟分组 ID（用于分组级预热判断）
	acquiredProxyBridge  profileProxyBridgeRef
	releaseProxyBridge   bool
	extensionPaths       []string
	extensionWarning     string
	assignedDebugPort    int
	startReadyTimeout    time.Duration
	startStableWindow    time.Duration
	maxStartAttempts     int
	totalReadyTimeout    time.Duration
}

var errBrowserStartRejectedExistingRuntime = errors.New("browser start rejected because the profile already has a runtime")

var clearBrowserSessionRestoreData = browser.ClearSessionRestoreData

func newBrowserStartInput(profileID string, extraLaunchArgs []string, startURLs []string, skipDefaultStartURLs bool, preferVisibleWindow bool, forceDirectProxy bool, proxyID string, proxyConfig string) browserStartInput {
	normalizedExtraLaunchArgs := normalizeNonEmptyStrings(extraLaunchArgs)

	return browserStartInput{
		ProfileID:            profileID,
		ExtraLaunchArgs:      normalizedExtraLaunchArgs,
		StartURLs:            normalizeNonEmptyStrings(startURLs),
		SkipDefaultStartURLs: skipDefaultStartURLs,
		PreferVisibleWindow:  preferVisibleWindow,
		ForceDirectProxy:     forceDirectProxy,
		TemporaryProxyID:     strings.TrimSpace(proxyID),
		TemporaryProxyConfig: strings.TrimSpace(proxyConfig),
	}
}

func (input browserStartInput) hasTemporaryProxy() bool {
	return strings.TrimSpace(input.TemporaryProxyID) != "" || strings.TrimSpace(input.TemporaryProxyConfig) != ""
}

func (plan *browserStartPlan) releaseBridgeIfNeeded(a *App) {
	if plan == nil || a == nil {
		return
	}
	if plan.releaseProxyBridge {
		a.releaseProxyBridgeRef(plan.acquiredProxyBridge)
	}
}

func (a *App) resolveBrowserStartProfile(input browserStartInput) (*BrowserProfile, bool, error) {
	log := logger.New("Browser")

	profile, exists := a.browserMgr.Profiles[input.ProfileID]
	if !exists {
		err := fmt.Errorf("实例启动失败：未找到实例配置（ID=%s）。请刷新列表后重试。", input.ProfileID)
		log.Error("实例不存在", logger.F("profile_id", input.ProfileID), logger.F("reason", err.Error()))
		return nil, false, err
	}
	a.ensureProfileLaunchCode(profile)
	if input.RejectExistingRuntime && browserProfileHasRuntime(a, profile, a.browserMgr.BrowserProcesses[input.ProfileID]) {
		return profile, false, fmt.Errorf("%w: 实例「%s」正在运行，请先停止实例后再迁移登录态", errBrowserStartRejectedExistingRuntime, profile.ProfileName)
	}

	if !profile.Running {
		return profile, false, nil
	}

	if !isBrowserProfileLive(profile, a.browserMgr.BrowserProcesses[input.ProfileID]) {
		log.Info("检测到实例运行状态已失效，准备重新启动",
			logger.F("profile_id", input.ProfileID),
			logger.F("pid", profile.Pid),
			logger.F("debug_port", profile.DebugPort),
		)
		a.markProfileStoppedLocked(input.ProfileID, profile)
		return profile, false, nil
	}

	if len(normalizeNonEmptyStrings(input.StartURLs)) == 0 && len(normalizeNonEmptyStrings(input.ExtraLaunchArgs)) == 0 {
		if a.launchServer != nil && profile.DebugReady {
			a.launchServer.SetActiveProfile(profile)
		}
		a.emitBrowserInstanceStarted(profile, true)
		return profile, true, nil
	}

	fingerprintExpectedArgs := a.fingerprintCheckExpectedArgsForRunningProfile(profile, input.ExtraLaunchArgs)
	resolvedStartURLs := a.resolveFingerprintCheckStartURLsForExpectedArgsAndProfile(profile.ProfileId, fingerprintExpectedArgs, profile, input.StartURLs)
	if err := a.openBrowserTabForRunningProfile(profile, input.ExtraLaunchArgs, resolvedStartURLs); err != nil {
		startErr := fmt.Errorf("实例已在运行，但新标签打开失败：%w", err)
		log.Error("运行中实例新标签打开失败",
			logger.F("profile_id", input.ProfileID),
			logger.F("debug_port", profile.DebugPort),
			logger.F("error", err.Error()),
			logger.F("reason", startErr.Error()),
		)
		profile.LastError = startErr.Error()
		return profile, true, startErr
	}

	if a.launchServer != nil && profile.DebugReady {
		a.launchServer.SetActiveProfile(profile)
	}
	a.emitBrowserInstanceStarted(profile, true)
	return profile, true, nil
}

func (a *App) prepareBrowserStartPlan(input browserStartInput, profile *BrowserProfile) (*browserStartPlan, error) {
	bookmarks := a.BookmarkList()
	sanitizedProfileLaunchArgs, sanitizedExtraLaunchArgs, fingerprintLaunchArgs, chromeBinaryPath, userDataDir, err := a.prepareBrowserLaunchContext(input, profile, bookmarks)
	if err != nil {
		return nil, err
	}

	effectiveProxy, acquiredProxyBridge, releaseProxyBridge, err := a.resolveBrowserStartProxy(input, profile)
	if err != nil {
		return nil, err
	}

	startReadyTimeout, startStableWindow := a.browserStartTimingSettings()
	maxStartAttempts := browserStartAttemptCount()
	totalReadyTimeout := time.Duration(maxStartAttempts) * startReadyTimeout
	restoreLastSession := profileRestoreLastSession(profile, a.config)
	fingerprintExpectedArgs := combineFingerprintExpectedArgs(fingerprintLaunchArgs, sanitizedProfileLaunchArgs, sanitizedExtraLaunchArgs)
	defaultStartURLs := a.resolveFingerprintCheckStartURLsForExpectedArgsAndProfile(profile.ProfileId, fingerprintExpectedArgs, profile, mergeStartURLs(browserDefaultStartURLs(a.config), bookmarkStartURLs(bookmarks)))
	startURLs := a.resolveFingerprintCheckStartURLsForExpectedArgsAndProfile(profile.ProfileId, fingerprintExpectedArgs, profile, input.StartURLs)
	var (
		launchTargets        []string
		deferredStartTargets []string
		deferredStartNewTabs bool
	)
	if input.Silent {
		// 静默启动：命令行不带任何启动 URL，窗口由内部扩展在调试就绪后原子地最小化创建。
		deferredStartTargets = normalizeNonEmptyStrings(resolveConfiguredStartTargets(startURLs, defaultStartURLs, input.SkipDefaultStartURLs))
		if len(deferredStartTargets) == 0 {
			deferredStartTargets = []string{"about:blank"}
		}
		restoreLastSession = false
		sanitizedProfileLaunchArgs = filterSilentVisibleLaunchArgs(sanitizedProfileLaunchArgs)
		sanitizedExtraLaunchArgs = filterSilentVisibleLaunchArgs(sanitizedExtraLaunchArgs)
		fingerprintLaunchArgs = filterSilentVisibleLaunchArgs(fingerprintLaunchArgs)
	} else {
		launchTargets, deferredStartTargets, deferredStartNewTabs = buildBrowserLaunchTargets(
			startURLs,
			defaultStartURLs,
			input.SkipDefaultStartURLs,
			restoreLastSession,
			browserLightStartEnabled(a.config),
		)
	}

	assignedDebugPort, err := nextAvailablePort()
	if err != nil {
		if releaseProxyBridge {
			a.releaseProxyBridgeRef(acquiredProxyBridge)
		}
		startErr := fmt.Errorf("实例启动失败：本地调试端口分配失败。原因：%v。请关闭占用端口的程序后重试。", err)
		logger.New("Browser").Error("调试端口分配失败",
			logger.F("profile_id", input.ProfileID),
			logger.F("error", err.Error()),
			logger.F("reason", startErr.Error()),
		)
		profile.LastError = startErr.Error()
		return nil, startErr
	}

	// 插件通过启动参数加载未打包目录：只对本次启动生效，不写注册表、
	// 不写 Chrome 的 Secure Preferences，宿主机与其他实例都不受影响。
	extensionPaths := a.browserMgr.ProfileExtensionLoadPaths(profile)
	instanceArgs := buildBrowserLaunchArgs(userDataDir, assignedDebugPort, effectiveProxy, fingerprintLaunchArgs, sanitizedProfileLaunchArgs, sanitizedExtraLaunchArgs, extensionPaths, launchTargets, restoreLastSession)
	if input.Silent {
		// 启动阶段不创建任何可见窗口：不追加启动 URL，并追加 --no-startup-window。
		instanceArgs = append(instanceArgs, "--no-startup-window")
	}
	extensionWarning := ""

	return &browserStartPlan{
		profile:              profile,
		chromeBinaryPath:     chromeBinaryPath,
		userDataDir:          userDataDir,
		args:                 instanceArgs,
		deferredStartTargets: deferredStartTargets,
		deferredStartNewTabs: deferredStartNewTabs,
		silent:               input.Silent,
		effectiveProxy:       effectiveProxy,
		prewarmGroupName:     a.resolvePrewarmGroupName(profile),
		prewarmVirtualGroupID: a.resolvePrewarmVirtualGroupID(profile),
		acquiredProxyBridge:  acquiredProxyBridge,
		releaseProxyBridge:   releaseProxyBridge,
		extensionPaths:       extensionPaths,
		extensionWarning:     extensionWarning,
		assignedDebugPort:    assignedDebugPort,
		startReadyTimeout:    startReadyTimeout,
		startStableWindow:    startStableWindow,
		maxStartAttempts:     maxStartAttempts,
		totalReadyTimeout:    totalReadyTimeout,
	}, nil
}

// joinBrowserStartWarnings 合并启动阶段的多条提示，空值自动跳过。
func joinBrowserStartWarnings(parts ...string) string {
	joined := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			joined = append(joined, trimmed)
		}
	}
	return strings.Join(joined, "；")
}

func joinBrowserStartExtensionWarnings(warnings []error) string {
	if len(warnings) == 0 {
		return ""
	}
	parts := make([]string, 0, len(warnings))
	for _, warning := range warnings {
		if warning == nil {
			continue
		}
		parts = append(parts, strings.TrimSpace(warning.Error()))
	}
	joined := strings.Join(parts, "；")
	if len(joined) > 500 {
		joined = joined[:500] + "…"
	}
	return joined
}

func (a *App) fingerprintCheckExpectedArgsForRunningProfile(profile *BrowserProfile, _ []string) []string {
	return a.fingerprintCheckExpectedArgsFromLockedProfile(profile)
}

func (a *App) prepareBrowserLaunchContext(input browserStartInput, profile *BrowserProfile, bookmarks []BrowserBookmark) ([]string, []string, []string, string, string, error) {
	log := logger.New("Browser")

	sanitizedProfileLaunchArgs, managedProfileArgs := sanitizeManagedLaunchArgs(profile.LaunchArgs)
	sanitizedExtraLaunchArgs, managedExtraArgs := sanitizeManagedLaunchArgs(input.ExtraLaunchArgs)
	logManagedLaunchArgOverrides(log, input.ProfileID, "profile.launchArgs", managedProfileArgs)
	logManagedLaunchArgOverrides(log, input.ProfileID, "start.extraLaunchArgs", managedExtraArgs)

	proxyChanged, proxyNotice, proxyErr := a.browserMgr.ApplyDefaults(profile)
	if proxyChanged {
		_ = a.browserMgr.SaveProfiles()
	}
	// 代理绑定被自动修正（按快照找回节点 / 改用配置快照）时必须让用户看见，
	// 由 execute 阶段并入 RuntimeWarning 返回给前端。
	if proxyNotice != "" {
		profile.RuntimeWarning = proxyNotice
	}
	if proxyErr != nil {
		startErr := fmt.Errorf("实例启动失败：%w", proxyErr)
		log.Error("代理绑定不可用",
			logger.F("profile_id", input.ProfileID),
			logger.F("proxy_id", profile.ProxyId),
			logger.F("error", proxyErr.Error()),
			logger.F("reason", startErr.Error()),
		)
		profile.LastError = startErr.Error()
		return nil, nil, nil, "", "", startErr
	}

	chromeBinaryPath, err := a.browserMgr.ResolveChromeBinary(profile)
	if err != nil {
		startErr := fmt.Errorf("实例启动失败：%w", err)
		log.Error("内核路径解析失败",
			logger.F("profile_id", input.ProfileID),
			logger.F("error", err.Error()),
			logger.F("reason", startErr.Error()),
		)
		profile.LastError = startErr.Error()
		return nil, nil, nil, "", "", startErr
	}

	userDataDir := a.browserMgr.ResolveUserDataDir(profile)
	if err := os.MkdirAll(userDataDir, 0o755); err != nil {
		startErr := fmt.Errorf("实例启动失败：无法创建用户数据目录 %s。原因：%w。请检查目录权限或路径配置。", userDataDir, err)
		log.Error("用户数据目录创建失败",
			logger.F("profile_id", input.ProfileID),
			logger.F("dir", userDataDir),
			logger.F("error", err.Error()),
			logger.F("reason", startErr.Error()),
		)
		profile.LastError = startErr.Error()
		return nil, nil, nil, "", "", startErr
	}
	if input.RejectExistingRuntime {
		if _, ok := detectBrowserRuntimeByUserDataDir(userDataDir); ok {
			return nil, nil, nil, "", "", fmt.Errorf("%w: 实例「%s」已有浏览器运行，请先停止实例后再迁移登录态", errBrowserStartRejectedExistingRuntime, profile.ProfileName)
		}
	}

	fingerprintLaunchArgs := a.buildBrowserFingerprintCapabilityReport(input.ProfileID, profile.CoreId, profile.FingerprintArgs).LaunchArgs
	fingerprintExpectedArgs := combineFingerprintExpectedArgs(fingerprintLaunchArgs, sanitizedProfileLaunchArgs, sanitizedExtraLaunchArgs)
	runtimeBookmarks, fingerprintBookmarkURL, bookmarkErr := a.runtimeBookmarksForProfileExpectedArgsAndProfile(profile.ProfileId, fingerprintExpectedArgs, profile, bookmarks)
	if bookmarkErr != nil {
		log.Error("指纹检测书签生成失败", logger.F("profile_id", input.ProfileID), logger.F("error", bookmarkErr.Error()))
		runtimeBookmarks = bookmarks
	}
	if fingerprintBookmarkURL != "" {
		if _, err := browser.ReplaceBookmarkURL(userDataDir, fingerprintCheckBookmarkURL, fingerprintBookmarkURL); err != nil {
			log.Warn("旧指纹检测书签更新失败", logger.F("profile_id", input.ProfileID), logger.F("error", err.Error()))
		}
	}
	if err := browser.EnsureDefaultBookmarks(userDataDir, runtimeBookmarks); err != nil {
		log.Error("默认书签写入失败", logger.F("error", err.Error()))
	}
	if err := writeBrowserLanguagePreferences(userDataDir, fingerprintLaunchArgs); err != nil {
		log.Error("浏览器语言偏好写入失败", logger.F("profile_id", input.ProfileID), logger.F("error", err.Error()))
	}

	if detection, ok := detectBrowserRuntimeByActivePort(userDataDir); ok && detection.DebugReady {
		if input.RejectExistingRuntime {
			return nil, nil, nil, "", "", fmt.Errorf("%w: 实例「%s」已有浏览器运行，请先停止实例后再迁移登录态", errBrowserStartRejectedExistingRuntime, profile.ProfileName)
		}
		a.markProfileLastLaunchArgsLocked(profile, nil)
		a.markProfileRunningLocked(input.ProfileID, profile, nil, detection.PID, detection.DebugPort, true, "")
		log.Warn("检测到同一用户数据目录已有浏览器运行，已接管为当前实例状态",
			logger.F("profile_id", input.ProfileID),
			logger.F("user_data_dir", userDataDir),
			logger.F("pid", detection.PID),
			logger.F("debug_port", detection.DebugPort),
		)
		if len(normalizeNonEmptyStrings(input.StartURLs)) == 0 && len(normalizeNonEmptyStrings(input.ExtraLaunchArgs)) == 0 {
			return nil, nil, nil, "", "", errBrowserStartHandledByRecoveredRuntime
		}
		fingerprintExpectedArgs := a.fingerprintCheckExpectedArgsForRunningProfile(profile, input.ExtraLaunchArgs)
		resolvedStartURLs := a.resolveFingerprintCheckStartURLsForExpectedArgsAndProfile(profile.ProfileId, fingerprintExpectedArgs, profile, input.StartURLs)
		if err := a.openBrowserTabForRunningProfile(profile, input.ExtraLaunchArgs, resolvedStartURLs); err != nil {
			startErr := fmt.Errorf("实例已在运行，但新标签打开失败：%w", err)
			profile.LastError = startErr.Error()
			return nil, nil, nil, "", "", startErr
		}
		return nil, nil, nil, "", "", errBrowserStartHandledByRecoveredRuntime
	}
	if input.RejectExistingRuntime {
		if _, ok := detectBrowserRuntimeByUserDataDir(userDataDir); ok {
			return nil, nil, nil, "", "", fmt.Errorf("%w: 实例「%s」已有浏览器运行，请先停止实例后再迁移登录态", errBrowserStartRejectedExistingRuntime, profile.ProfileName)
		}
	}

	// 同一用户数据目录存在无法通过调试端口接管的残留浏览器进程时
	// （例如旧版本插件安装助手抢占成为实例进程，或状态丢失后的残留），
	// 后续启动会被 Chrome 单实例机制交接而误报“就绪前退出”，启动前清理。
	if terminated, terminateErr := terminateBrowserUserDataOrphans(userDataDir, 5*time.Second); terminateErr != nil {
		log.Warn("清理无调试端口的残留浏览器进程失败",
			logger.F("profile_id", input.ProfileID),
			logger.F("user_data_dir", userDataDir),
			logger.F("error", terminateErr.Error()),
		)
	} else if terminated {
		log.Warn("检测到无调试端口的残留浏览器进程，已结束并重新启动实例",
			logger.F("profile_id", input.ProfileID),
			logger.F("user_data_dir", userDataDir),
		)
	}

	if !profileRestoreLastSession(profile, a.config) {
		if err := clearBrowserSessionRestoreData(userDataDir); err != nil {
			if terminated, terminateErr := terminateBrowserProcessesByUserDataDir(userDataDir, 5*time.Second); terminateErr == nil && terminated {
				log.Warn("会话缓存被旧浏览器进程占用，已结束占用进程并重试清理",
					logger.F("profile_id", input.ProfileID),
					logger.F("user_data_dir", userDataDir),
				)
				if retryErr := clearBrowserSessionRestoreData(userDataDir); retryErr == nil {
					return sanitizedProfileLaunchArgs, sanitizedExtraLaunchArgs, fingerprintLaunchArgs, chromeBinaryPath, userDataDir, nil
				} else {
					err = retryErr
				}
			} else if terminateErr != nil {
				log.Warn("会话缓存清理失败后尝试结束占用进程失败",
					logger.F("profile_id", input.ProfileID),
					logger.F("user_data_dir", userDataDir),
					logger.F("error", terminateErr.Error()),
				)
			}
			sessionDir := filepath.Join(userDataDir, "Default", "Sessions")
			startErr := fmt.Errorf("实例启动失败：无法清理上次会话缓存 %s。原因：%w。请关闭占用该目录的浏览器进程后重试。", sessionDir, err)
			log.Error("会话恢复缓存清理失败",
				logger.F("profile_id", input.ProfileID),
				logger.F("dir", sessionDir),
				logger.F("error", err.Error()),
				logger.F("reason", startErr.Error()),
			)
			profile.LastError = startErr.Error()
			return nil, nil, nil, "", "", startErr
		}
	}

	return sanitizedProfileLaunchArgs, sanitizedExtraLaunchArgs, fingerprintLaunchArgs, chromeBinaryPath, userDataDir, nil
}

func buildBrowserLaunchArgs(userDataDir string, debugPort int, effectiveProxy string, fingerprintLaunchArgs []string, sanitizedProfileLaunchArgs []string, sanitizedExtraLaunchArgs []string, extensionPaths []string, launchTargets []string, restoreLastSession bool) []string {
	args := []string{
		fmt.Sprintf("--user-data-dir=%s", userDataDir),
		fmt.Sprintf("--remote-debugging-port=%d", debugPort),
		"--disable-session-crashed-bubble",
	}
	if restoreLastSession {
		args = append(args, "--restore-last-session")
	}
	if len(extensionPaths) > 0 {
		args = append(args, "--load-extension="+strings.Join(extensionPaths, ","))
	}

	if effectiveProxy == "direct://" {
		args = append(args, "--no-proxy-server")
	} else if effectiveProxy != "" {
		args = append(args, fmt.Sprintf("--proxy-server=%s", effectiveProxy))
	}

	args = append(args, normalizeNonEmptyStrings(fingerprintLaunchArgs)...)
	args = append(args, sanitizedProfileLaunchArgs...)
	args = append(args, sanitizedExtraLaunchArgs...)
	return browser.BuildLaunchArgs(args, launchTargets)
}
