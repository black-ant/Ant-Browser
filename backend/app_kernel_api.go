package backend

import (
	"context"
	"fmt"
	"os"
	goruntime "runtime"
	"strings"
	"time"

	"ant-chrome/backend/internal/browser"
	"ant-chrome/backend/internal/kernel"
	"ant-chrome/backend/internal/kernel/check"
	"ant-chrome/backend/internal/logger"
)

const kernelCheckTimeout = 90 * time.Second

// BrowserCoreBackendOption 是一种可选的内核类型。
type BrowserCoreBackendOption struct {
	Value       string   `json:"value"`
	Label       string   `json:"label"`
	Description string   `json:"description"`
	Env         []string `json:"env"`
	EnvExample  []string `json:"envExample"`
}

// BrowserCoreCapabilities 是一个内核的能力检测结果。
type BrowserCoreCapabilities struct {
	CoreId    string                    `json:"coreId"`
	Kernel    string                    `json:"kernel"`
	Version   string                    `json:"version"`
	Checked   bool                      `json:"checked"`
	CheckedAt string                    `json:"checkedAt"`
	Results   []BrowserCoreCapabilityOf `json:"results"`
}

// BrowserCoreCapabilityOf 是单项能力的结果，status 取值见 kernel.Status。
type BrowserCoreCapabilityOf struct {
	Id     string `json:"id"`
	Label  string `json:"label"`
	Status string `json:"status"`
	Detail string `json:"detail"`
}

// BrowserCoreBackendOptions 返回可选的内核类型，包括用户自己添加的。
func (a *App) BrowserCoreBackendOptions() []BrowserCoreBackendOption {
	specs := kernel.Default().List()
	options := make([]BrowserCoreBackendOption, 0, len(specs))
	for _, spec := range specs {
		options = append(options, BrowserCoreBackendOption{
			Value: spec.ID, Label: spec.Name, Description: spec.Description,
			Env: append([]string{}, spec.Env...), EnvExample: append([]string{}, spec.EnvExample...),
		})
	}
	return options
}

// BrowserCoreValidateForBackend 按指定的内核类型校验目录。
func (a *App) BrowserCoreValidateForBackend(corePath string, coreBackend string) BrowserCoreValidateResult {
	if a == nil || a.browserMgr == nil {
		return BrowserCoreValidateResult{Valid: false, Message: "browser manager is nil"}
	}
	return a.browserMgr.ValidateCorePathForBackend(corePath, coreBackend)
}

// BrowserCoreCapabilityList 返回所有内核已有的检测结果，不会启动浏览器。
func (a *App) BrowserCoreCapabilityList() []BrowserCoreCapabilities {
	if a == nil || a.browserMgr == nil {
		return []BrowserCoreCapabilities{}
	}
	cores := a.browserMgr.ListCores()
	list := make([]BrowserCoreCapabilities, 0, len(cores))
	for _, core := range cores {
		report, _ := a.kernels.capabilities.Report(core.CoreBackend, a.coreIdentity(core))
		list = append(list, coreCapabilitiesOf(core, report))
	}
	return list
}

// BrowserCoreCheck 立即启动一次内核，检测它支持哪些能力。使用临时用户目录，不影响任何实例。
func (a *App) BrowserCoreCheck(coreId string) (BrowserCoreCapabilities, error) {
	if a == nil || a.browserMgr == nil {
		return BrowserCoreCapabilities{}, fmt.Errorf("浏览器管理器未初始化")
	}
	core, ok := a.browserMgr.GetCore(coreId)
	if !ok {
		return BrowserCoreCapabilities{}, fmt.Errorf("内核不存在: %s", coreId)
	}
	ctx, cancel := context.WithTimeout(context.Background(), kernelCheckTimeout)
	defer cancel()
	report, err := a.checkCore(ctx, core)
	if err != nil {
		return BrowserCoreCapabilities{}, fmt.Errorf("检测内核失败：%w", err)
	}
	return coreCapabilitiesOf(core, report), nil
}

func (a *App) checkCore(ctx context.Context, core BrowserCore) (kernel.Report, error) {
	a.kernels.checkMu.Lock()
	defer a.kernels.checkMu.Unlock()

	spec := browser.KernelForCore(core)
	if spec == nil {
		return kernel.Report{}, fmt.Errorf("%s", missingKernelMessage(core))
	}
	exe, err := a.browserMgr.ResolveCoreExecutable(core)
	if err != nil {
		return kernel.Report{}, err
	}
	report, err := check.Run(ctx, check.Options{
		Spec: spec, Executable: exe, Version: a.coreIdentity(core), Env: core.CoreEnv, ExtraArgs: a.kernelHostArgs(),
	})
	if err != nil {
		return report, err
	}
	logger.New("Kernel").Info("内核检测完成",
		logger.F("core_id", core.CoreId),
		logger.F("kernel", report.Kernel),
		logger.F("version", report.Version),
		logger.F("unsupported", report.UnsupportedLabels()),
	)
	return report, a.kernels.capabilities.Save(report)
}

// kernelHostArgs 返回当前机器启动浏览器必须带的参数。只挑与环境有关的，实例自己的参数不参与检测。
func (a *App) kernelHostArgs() []string {
	var args []string
	if goruntime.GOOS == "linux" && os.Geteuid() == 0 {
		args = append(args, "--no-sandbox")
	}
	if a.config == nil {
		return args
	}
	for _, arg := range a.config.Browser.DefaultLaunchArgs {
		switch kernel.ArgKey(arg) {
		case "--no-sandbox", "--disable-setuid-sandbox", "--disable-gpu", "--disable-dev-shm-usage", "--ozone-platform":
			args = append(args, strings.TrimSpace(arg))
		}
	}
	return args
}

// checkNewCore 在新增、导入或下载内核后自动检测一次。同一版本已经检测过就不再重复。
func (a *App) checkNewCore(core BrowserCore) {
	if !a.startupReady.Load() {
		// 启动阶段扫描到的内核不自动检测，避免拖慢启动；用户可以在内核管理里手动检测。
		return
	}
	if _, err := a.browserMgr.ResolveCoreExecutable(core); err != nil {
		return
	}
	if report, ok := a.kernels.capabilities.Report(core.CoreBackend, a.coreIdentity(core)); ok && !report.CheckedAt.IsZero() {
		return
	}
	err := a.startBackgroundTask(func(ctx context.Context) {
		ctx, cancel := context.WithTimeout(ctx, kernelCheckTimeout)
		defer cancel()
		if _, err := a.checkCore(ctx, core); err != nil {
			logger.New("Kernel").Warn("内核检测失败", logger.F("core_id", core.CoreId), logger.F("error", err.Error()))
		}
	})
	if err != nil {
		logger.New("Kernel").Warn("内核检测没有执行", logger.F("core_id", core.CoreId), logger.F("error", err.Error()))
	}
}

func coreCapabilitiesOf(core BrowserCore, report kernel.Report) BrowserCoreCapabilities {
	result := BrowserCoreCapabilities{CoreId: core.CoreId, Kernel: core.CoreBackend, Version: report.Version, Checked: !report.CheckedAt.IsZero()}
	if result.Checked {
		result.CheckedAt = report.CheckedAt.Format(time.RFC3339)
	}
	for _, row := range report.Summary() {
		result.Results = append(result.Results, BrowserCoreCapabilityOf{
			Id: string(row.ID), Label: row.Label, Status: string(row.Status), Detail: row.Detail,
		})
	}
	return result
}
