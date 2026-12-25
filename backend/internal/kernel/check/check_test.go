package check

import (
	"context"
	"os"
	"path/filepath"
	goruntime "runtime"
	"testing"

	"ant-chrome/backend/internal/kernel"
	"ant-chrome/backend/internal/kernel/kerneltest"
)

func TestMain(m *testing.M) {
	if kerneltest.Main() {
		return
	}
	os.Exit(m.Run())
}

func TestRunReportsCapabilities(t *testing.T) {
	if goruntime.GOOS == "windows" {
		t.Skip("假内核用 shell 脚本启动")
	}
	// 其他包的测试也会同时检测内核，用单独的临时目录才能准确判断有没有清理。
	t.Setenv("TMPDIR", t.TempDir())
	dir := t.TempDir()
	logPath := kerneltest.Install(t, dir, "chrome", false)
	spec, _ := kernel.NewRegistry().Get("chromium")
	report, err := Run(context.Background(), Options{Spec: spec, Executable: filepath.Join(dir, "chrome"), ExtraArgs: []string{"--no-sandbox"}})
	if err != nil {
		t.Fatal(err)
	}
	if report.Version != "1.2.3.4" || report.Kernel != "chromium" || report.CheckedAt.IsZero() {
		t.Errorf("报告信息不完整: %+v", report)
	}
	for capability, want := range map[kernel.Capability]kernel.Status{
		kernel.CapControl:    kernel.StatusSupported,
		kernel.CapTabs:       kernel.StatusSupported,
		kernel.CapCookies:    kernel.StatusSupported,
		kernel.CapClose:      kernel.StatusSupported,
		kernel.CapExtensions: kernel.StatusUnsupported,
		kernel.CapEvaluate:   kernel.StatusUnsupported,
		// 打包失败可能是环境问题，不能断定不支持。
		kernel.CapPackExtension: kernel.StatusFailed,
	} {
		if got := report.Results[capability]; got.Status != want {
			t.Errorf("%s = %s（%s），应为 %s", capability, got.Status, got.Detail, want)
		}
	}
	for _, args := range kerneltest.Launches(t, logPath) {
		for _, arg := range args {
			if value := kernel.ArgKey(arg); value == "--user-data-dir" && !filepath.IsAbs(arg[len("--user-data-dir="):]) {
				t.Errorf("必须使用独立的用户目录: %s", arg)
			}
		}
	}
	if left, _ := filepath.Glob(filepath.Join(os.TempDir(), "ant-kernel-check-*")); len(left) > 0 {
		t.Errorf("检测目录没有清理: %v", left)
	}
}

func TestRunFailsWhenKernelExits(t *testing.T) {
	if goruntime.GOOS == "windows" {
		t.Skip("使用 shell 脚本")
	}
	exe := filepath.Join(t.TempDir(), "chrome")
	if err := os.WriteFile(exe, []byte("#!/bin/sh\necho 'libnss3.so: cannot open' >&2\nexit 127\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	spec, _ := kernel.NewRegistry().Get("chromium")
	if _, err := Run(context.Background(), Options{Spec: spec, Executable: exe}); err == nil {
		t.Fatal("内核启动不起来时应当返回错误，而不是一份全部不支持的报告")
	} else {
		t.Log(err)
	}
}
