package browser

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"ant-chrome/backend/internal/config"
	"ant-chrome/backend/internal/kernel"
)

func newKernelTestManager(t *testing.T, cores ...Core) (*Manager, string) {
	t.Helper()
	root := t.TempDir()
	manager := NewManager(&config.Config{}, root)
	manager.CoreDAO = newMigratedCoreDAO(t)
	for _, core := range cores {
		if err := manager.CoreDAO.Upsert(core); err != nil {
			t.Fatal(err)
		}
	}
	return manager, root
}

func kernelExecutable(t *testing.T, id string) string {
	t.Helper()
	spec, ok := kernel.Default().Get(id)
	if !ok || len(spec.Candidates()) == 0 {
		t.Skipf("%s 没有当前平台的可执行文件", id)
	}
	return filepath.FromSlash(spec.Candidates()[0])
}

func putExecutable(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
}

// 功能代码只会调用 GetChromeVersion(路径)，不会告诉我们内核类型。
func TestGetChromeVersionFollowsKernelOfPath(t *testing.T) {
	manager, root := newKernelTestManager(t,
		Core{CoreId: "cloak", CoreName: "Cloak", CorePath: "chrome/cloak", CoreBackend: "cloak", IsDefault: true},
		Core{CoreId: "fp", CoreName: "FP", CorePath: "chrome/fp"},
	)
	putExecutable(t, filepath.Join(root, "chrome", "cloak", "chromium-146.0.7680.177.5", kernelExecutable(t, "cloak")))
	if err := os.MkdirAll(filepath.Join(root, "chrome", "fp"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "chrome", "fp", "manifest.json"), []byte(`{"version":"144.0.7559.132"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{
		"chrome/cloak": "146.0.7680.177.5", "./chrome/cloak/": "146.0.7680.177.5",
		"chrome/fp": "144.0.7559.132", "": "", "chrome/missing": "",
	} {
		if got := manager.GetChromeVersion(path); got != want {
			t.Errorf("GetChromeVersion(%q) = %q，应为 %q", path, got, want)
		}
	}
	// 读不到版本时会按写死的旧版本号下载插件。
	if got := manager.resolveDownloadChromeVersion(); !strings.HasPrefix(got, "146.") {
		t.Errorf("下载插件应当按 Cloak 的真实版本，实际 %q", got)
	}
	info := manager.GetCoresExtendedInfo()
	if len(info) != 2 || info[0].ChromeVersion != "146.0.7680.177.5" || info[1].ChromeVersion != "144.0.7559.132" {
		t.Errorf("内核列表信息不对: %+v", info)
	}
}

func TestResolveAndValidateUseSelectedKernel(t *testing.T) {
	manager, root := newKernelTestManager(t,
		Core{CoreId: "cloak", CoreName: "Cloak", CorePath: "chrome/cloak", CoreBackend: "cloak"},
		Core{CoreId: "gone", CoreName: "Gone", CorePath: "chrome/cloak2", CoreBackend: "removed-kernel"},
	)
	exe := kernelExecutable(t, "cloak")
	for _, version := range []string{"chromium-146.0.7680.177.5", "chromium-148.0.7778.215.3-pro"} {
		putExecutable(t, filepath.Join(root, "chrome", "cloak", version, exe))
	}
	putExecutable(t, filepath.Join(root, "chrome", "cloak2", exe))

	core, _ := manager.GetCore("cloak")
	path, err := manager.ResolveCoreExecutable(core)
	if err != nil || !strings.Contains(path, "chromium-148.") {
		t.Fatalf("应当启动版本最高的程序: %q, %v", path, err)
	}
	if result := manager.ValidateCorePath("chrome/cloak"); !result.Valid || !strings.Contains(result.Message, "chromium-148.") {
		t.Errorf("校验结果应与实际启动的一致: %+v", result)
	}

	// 描述文件缺失：明确报错，不能当成另一种内核启动，也不能改掉数据库里的类型。
	gone, _ := manager.GetCore("gone")
	if gone.CoreBackend != "removed-kernel" {
		t.Fatalf("内核类型被改成了 %q", gone.CoreBackend)
	}
	if _, err := manager.ResolveCoreExecutable(gone); err == nil || !strings.Contains(err.Error(), "removed-kernel") {
		t.Errorf("应当说明缺少哪个描述文件: %v", err)
	}
	if result := manager.ValidateCorePath("chrome/cloak2"); result.Valid {
		t.Error("缺少描述文件的内核不应显示为有效")
	}
	if result := manager.ValidateCorePathForBackend("chrome/cloak2", "cloak"); !result.Valid {
		t.Errorf("编辑时应按新选的类型校验: %+v", result)
	}
}

func TestSaveCoreKeepsOrDetectsKernel(t *testing.T) {
	manager, root := newKernelTestManager(t, Core{
		CoreId: "cloak", CoreName: "Cloak", CorePath: "chrome/cloak", CoreBackend: "cloak", CoreEnv: []string{"CLOAKBROWSER_LICENSE_KEY=k"},
	}, Core{CoreId: "gone", CoreName: "Gone", CorePath: "x", CoreBackend: "removed-kernel"})
	var saved []Core
	manager.OnCoreSaved = func(core Core) { saved = append(saved, core) }

	// 重新下载流程保存时不带类型和环境变量。
	if err := manager.SaveCore(CoreInput{CoreId: "cloak", CoreName: "改名", CorePath: "chrome/cloak"}); err != nil {
		t.Fatal(err)
	}
	core, _ := manager.GetCore("cloak")
	if core.CoreName != "改名" || core.CoreBackend != "cloak" || !reflect.DeepEqual(core.CoreEnv, []string{"CLOAKBROWSER_LICENSE_KEY=k"}) {
		t.Errorf("没有填写的类型和环境变量应当保留: %+v", core)
	}
	// 归档导入流程只知道目录。
	putExecutable(t, filepath.Join(root, "chrome", "clearcote-151.0.7922.108-linux-arm64", kernelExecutable(t, "clearcote")))
	if err := manager.SaveCore(CoreInput{CoreId: "new", CoreName: "新内核", CorePath: "chrome/clearcote-151.0.7922.108-linux-arm64"}); err != nil {
		t.Fatal(err)
	}
	if core, _ := manager.GetCore("new"); core.CoreBackend != "clearcote" {
		t.Errorf("导入的内核应当按目录识别类型，实际 %q", core.CoreBackend)
	}
	if len(saved) != 2 || saved[1].CoreBackend != "clearcote" {
		t.Errorf("保存后应当通知: %+v", saved)
	}
	if err := manager.SaveCore(CoreInput{CoreId: "gone", CoreName: "仍可改名", CorePath: "x", CoreBackend: "removed-kernel"}); err != nil {
		t.Errorf("描述文件缺失时仍应允许改名: %v", err)
	}
	if err := manager.SaveCore(CoreInput{CoreName: "错的", CorePath: "x", CoreBackend: "no-such-kernel"}); err == nil {
		t.Error("不能新选一个不存在的类型")
	}
}

func TestDetectCoreBackend(t *testing.T) {
	root := t.TempDir()
	cloak := filepath.Join(root, "a")
	putExecutable(t, filepath.Join(cloak, "chromium-148.0.7778.215", kernelExecutable(t, "cloak")))
	plain := filepath.Join(root, "plain")
	putExecutable(t, filepath.Join(plain, filepath.FromSlash(CoreExecutableCandidates()[0])))
	for dir, want := range map[string]string{
		cloak: "cloak", plain: kernel.FingerprintChromium, filepath.Join(root, "missing"): kernel.FingerprintChromium,
		filepath.Join(root, "Clearcote-x"): "clearcote",
	} {
		if got := DetectCoreBackend(dir); got != want {
			t.Errorf("DetectCoreBackend(%s) = %q，应为 %q", filepath.Base(dir), got, want)
		}
	}
	core := WithDetectedBackend(cloak, Core{CoreId: "core-a", CoreName: "Chrome a"})
	if core.CoreBackend != "cloak" || core.CoreName != "Cloak a" {
		t.Errorf("自动扫描到的内核: %+v", core)
	}
}

func TestFingerprintDefaultsPerKernel(t *testing.T) {
	manager := NewManager(&config.Config{}, t.TempDir())
	manager.Config.Browser.DefaultFingerprintArgs = []string{"--fingerprint-brand=Chrome", "--fingerprinting-client-rects-noise", "--timezone=Asia/Shanghai"}
	manager.Config.Browser.Cores = []Core{
		{CoreId: "cloak", CoreBackend: "cloak"}, {CoreId: "fp", IsDefault: true}, {CoreId: "gone", CoreBackend: "removed-kernel"},
	}
	if got := manager.defaultFingerprintArgsForCore("cloak"); !reflect.DeepEqual(got, []string{"--fingerprint-brand=Chrome"}) {
		t.Errorf("Cloak 默认参数 = %q", got)
	}
	for _, id := range []string{"fp", "", "default"} {
		if got := manager.defaultFingerprintArgsForCore(id); len(got) != 3 {
			t.Errorf("%q 应当使用全部默认参数，实际 %q", id, got)
		}
	}
	legacy := []string{"--fingerprint-brand=Chrome", "--fingerprint-platform=windows"}
	for id, want := range map[string]int{"fp": 5, "cloak": 2, "gone": 2} {
		if got := manager.upgradeLegacyMinimalFingerprintArgsForProfile(id, legacy); len(got) != want {
			t.Errorf("%s 补齐后有 %d 个参数，应为 %d", id, len(got), want)
		}
	}
}

func TestResolveProfileCoreFallsBackToDefault(t *testing.T) {
	manager := NewManager(&config.Config{}, t.TempDir())
	manager.Config.Browser.Cores = []Core{{CoreId: "fp"}, {CoreId: "cloak", CoreBackend: "cloak", IsDefault: true}}
	for coreId, want := range map[string]string{"fp": "fp", "": "cloak", "default": "cloak", "deleted": "cloak"} {
		if core, ok := manager.ResolveProfileCore(&Profile{CoreId: coreId}); !ok || core.CoreId != want {
			t.Errorf("%q 使用了 %q，应为 %q", coreId, core.CoreId, want)
		}
	}
}
