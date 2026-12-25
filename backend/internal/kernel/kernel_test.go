package kernel

import (
	"os"
	"path/filepath"
	"reflect"
	goruntime "runtime"
	"slices"
	"strings"
	"testing"
)

func mustGet(t *testing.T, id string) *Spec {
	t.Helper()
	spec, ok := NewRegistry().Get(id)
	if !ok {
		t.Fatalf("内置内核 %s 不存在", id)
	}
	return spec
}

func writeExecutable(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestParseRejectsInvalidSpecs(t *testing.T) {
	const base = `"id":"x","name":"X","executable":{"linux":["x"]}`
	cases := map[string]string{
		"拼错的字段":           `{` + base + `,"fingerprint":{"mode":"rules"},"excutable":{}}`,
		"非法 id":           `{"id":"../x","name":"X","executable":{"linux":["x"]},"fingerprint":{"mode":"rules"}}`,
		"缺少指纹模式":          `{` + base + `,"fingerprint":{}}`,
		"非 CDP 内核没有适配器":   `{` + base + `,"protocol":"juggler","fingerprint":{"mode":"rules"}}`,
		"适配器跳出目录":         `{` + base + `,"adapter":{"linux":"../evil"},"fingerprint":{"mode":"rules"}}`,
		"环境变量前缀过宽":        `{` + base + `,"env":["P"],"fingerprint":{"mode":"rules"}}`,
		"改名没有目标":          `{` + base + `,"fingerprint":{"mode":"rules","args":[{"name":"--a","action":"rename"}]}}`,
		"改名后又命中丢弃规则":      `{` + base + `,"fingerprint":{"mode":"rules","args":[{"name":"--a","action":"rename","to":"--b"},{"name":"--b","action":"drop"}]}}`,
		"重复的规则":           `{` + base + `,"fingerprint":{"mode":"rules","args":[{"name":"--a"},{"name":"--A"}]}}`,
		"版本正则没有分组":        `{` + base + `,"version":{"dirName":"^x"},"fingerprint":{"mode":"rules"}}`,
		"未知的期望字段":         `{` + base + `,"fingerprint":{"mode":"rules","expect":{"nope":["--a"]}}}`,
		"没有 executable 的": `{"id":"x","name":"X","fingerprint":{"mode":"rules"}}`,
	}
	for name, data := range cases {
		if _, err := Parse([]byte(data)); err == nil {
			t.Errorf("%s：应当报错", name)
		}
	}
	if _, err := Parse([]byte(`{` + base + `,"fingerprint":{"mode":"rules"}}`)); err != nil {
		t.Fatalf("合法的描述文件报错: %v", err)
	}
}

func TestNormalizeKeepsUnknownKernel(t *testing.T) {
	registry := NewRegistry()
	for input, want := range map[string]string{
		"": FingerprintChromium, " Fingerprint_Chromium ": FingerprintChromium,
		"cloak": "cloak", "CloakBrowser": "cloak", "cloak-browser": "cloak",
		// 描述文件丢失时必须保留原值，否则保存一次就会把用户的内核改成另一种。
		"my-kernel": "my-kernel",
	} {
		if got := registry.Normalize(input); got != want {
			t.Errorf("Normalize(%q) = %q，应为 %q", input, got, want)
		}
	}
	if _, ok := registry.Get("my-kernel"); ok {
		t.Error("不认识的内核不应返回描述")
	}
}

func TestLoadDirAddsAndReloadsUserKernels(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		if err := os.MkdirAll(filepath.Join(dir, name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name, "kernel.json"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("good", `{"id":"thorium","name":"Thorium","aliases":["th"],"executable":{"linux":["thorium"]},"detect":{"dirName":"^thorium"},"fingerprint":{"mode":"none"}}`)
	write("bad", `{"id":`)
	write("clash", `{"id":"cloak","name":"假的 Cloak","executable":{"linux":["x"]},"fingerprint":{"mode":"none"}}`)
	if err := os.WriteFile(filepath.Join(dir, "capabilities.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	registry := NewRegistry()
	if errs := registry.LoadDir(dir); len(errs) != 2 {
		t.Fatalf("应当只报告坏文件和重名两个错误，实际: %v", errs)
	}
	if spec, ok := registry.Get("TH"); !ok || spec.ID != "thorium" || spec.Builtin || spec.Dir == "" {
		t.Fatalf("用户内核没有加载: %+v", spec)
	}
	if spec, _ := registry.Get("cloak"); !spec.Builtin {
		t.Fatal("用户目录不能覆盖内置内核")
	}
	if spec, ok := registry.Detect(filepath.Join(t.TempDir(), "thorium-150")); !ok || spec.ID != "thorium" {
		t.Fatal("用户内核没有参与目录识别")
	}
	if err := os.RemoveAll(filepath.Join(dir, "good")); err != nil {
		t.Fatal(err)
	}
	registry.LoadDir(dir)
	if _, ok := registry.Get("th"); ok {
		t.Fatal("重新加载后，已删除的内核不应存在")
	}
	if errs := registry.LoadDir(filepath.Join(dir, "missing")); len(errs) != 0 {
		t.Fatalf("目录不存在不算错误: %v", errs)
	}
}

func TestCloakDirectoryNames(t *testing.T) {
	spec := mustGet(t, "cloak")
	for name, want := range map[string]string{
		"chromium-146.0.7680.177.5":       "146.0.7680.177.5",
		"chromium-148.0.7778.215.3-pro":   "148.0.7778.215.3",
		"chromium-v150.0.7871.114.6-pro":  "150.0.7871.114.6",
		"CHROMIUM-146.0.1":                "146.0.1",
		"chromium-foo":                    "",
		"chromium-148":                    "",
		"chromium-":                       "",
		"chrome-142":                      "",
		"xchromium-146.0.7680.177":        "",
		"chromium-146.0.7680.177-extract": "",
	} {
		if got := spec.versionFromName(name); got != want {
			t.Errorf("versionFromName(%q) = %q，应为 %q", name, got, want)
		}
	}
}

// 多个版本共存时，显示的版本号和实际启动的程序必须来自同一个目录：按字母序会先遇到 146，按版本应当用 148。
func TestVersionAndExecutableComeFromSameDirectory(t *testing.T) {
	spec := mustGet(t, "cloak")
	cache := t.TempDir()
	candidate := filepath.FromSlash(spec.Candidates()[0])
	for _, name := range []string{"chromium-146.0.7680.177.5", "chromium-148.0.7778.215.3-pro", "chromium-99.0.1"} {
		writeExecutable(t, filepath.Join(cache, name, candidate), "x")
	}
	if got := spec.DetectVersion(cache); got != "148.0.7778.215.3" {
		t.Fatalf("版本 = %q", got)
	}
	want := filepath.Join(cache, "chromium-148.0.7778.215.3-pro", candidate)
	if path, _, ok := spec.FindExecutable(cache); !ok || path != want {
		t.Fatalf("可执行文件 = %q，应为 %q", path, want)
	}
	old := filepath.Join(cache, "chromium-146.0.7680.177.5")
	if path, _, _ := spec.FindExecutable(old); path != filepath.Join(old, candidate) || spec.DetectVersion(old) != "146.0.7680.177.5" {
		t.Fatal("直接指定版本目录时应当使用该版本")
	}
}

func TestFindExecutableLayouts(t *testing.T) {
	spec := mustGet(t, "cloak")
	candidate := filepath.FromSlash(spec.Candidates()[0])

	nested := t.TempDir()
	writeExecutable(t, filepath.Join(nested, "a", "b", candidate), "x")
	if _, _, ok := spec.FindExecutable(nested); !ok {
		t.Error("应当能找到多套几层目录的程序")
	}
	direct := filepath.Join(t.TempDir(), candidate)
	writeExecutable(t, direct, "x")
	if path, _, ok := spec.FindExecutable(direct); !ok || path != direct {
		t.Error("应当接受直接填写的程序路径")
	}
	folder := t.TempDir()
	if err := os.MkdirAll(filepath.Join(folder, candidate), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := spec.FindExecutable(folder); ok {
		t.Error("同名目录不能当成程序")
	}
}

func TestDetectByDirectoryName(t *testing.T) {
	registry := NewRegistry()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "cache", "chromium-146.0.7680.177.5"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"cloakbrowser-linux-x64": "cloak", "cache": "cloak", "chromium-146.0.7680.177.5-pro": "cloak",
		"clearcote-151.0.7922.108-linux-arm64": "clearcote", "chrome-150": "", "chromium-150": "", "": "",
	} {
		dir := ""
		if name != "" {
			dir = filepath.Join(root, name)
		}
		got := ""
		if spec, ok := registry.Detect(dir); ok {
			got = spec.ID
		}
		if got != want {
			t.Errorf("Detect(%q) = %q，应为 %q", name, got, want)
		}
	}
}

// 旧版单内核结构把程序直接放在 chrome 目录下，旁边再放一个 Cloak 时不能把整个目录认成 Cloak。
func TestDetectIgnoresNestedKernelBesideProgram(t *testing.T) {
	root := t.TempDir()
	candidate := filepath.FromSlash(mustGet(t, "cloak").Candidates()[0])
	writeExecutable(t, filepath.Join(root, "chromium-146.0.7680.177.5", candidate), "x")
	if spec, ok := NewRegistry().Detect(root); !ok || spec.ID != "cloak" {
		t.Fatal("只有子目录时应当认出 Cloak")
	}
	writeExecutable(t, filepath.Join(root, candidate), "x")
	if spec, ok := NewRegistry().Detect(root); ok {
		t.Fatalf("目录里已有程序，不应按子目录认成 %s", spec.ID)
	}
}

func TestVersionSources(t *testing.T) {
	spec := mustGet(t, "clearcote")
	named := filepath.Join(t.TempDir(), "clearcote-151.0.7922.108-linux-arm64")
	if got := spec.DetectVersion(named); got != "151.0.7922.108" {
		t.Errorf("目录名版本 = %q", got)
	}
	manifest := t.TempDir()
	if err := os.WriteFile(filepath.Join(manifest, "150.0.1.2.manifest"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := spec.DetectVersion(manifest); got != "150.0.1.2" {
		t.Errorf("manifest 版本 = %q", got)
	}
	if goruntime.GOOS == "windows" {
		return
	}
	command := t.TempDir()
	exe := filepath.Join(command, filepath.FromSlash(spec.Candidates()[0]))
	writeExecutable(t, exe, "#!/bin/sh\necho run >> \"$(dirname \"$0\")/runs\"\necho 'Chromium 151.0.7922.108 unknown'\n")
	for range 3 {
		if got := spec.DetectVersion(command); got != "151.0.7922.108" {
			t.Fatalf("命令行版本 = %q", got)
		}
	}
	if runs, _ := os.ReadFile(filepath.Join(filepath.Dir(exe), "runs")); strings.Count(string(runs), "run") != 1 {
		t.Errorf("同一个程序只应执行一次 --version，实际 %q", runs)
	}
}

func TestCompareVersions(t *testing.T) {
	for _, item := range []struct {
		left, right string
		want        int
	}{
		{"148.0.1", "146.9.9", 1}, {"146.0.7680.177", "146.0.7680.177.5", -1},
		{"146.0.1", "146.0.1", 0}, {"10.0.0", "9.9.9", 1}, {"1.0", "1.0.0", 0},
	} {
		if got := CompareVersions(item.left, item.right); got != item.want {
			t.Errorf("CompareVersions(%q, %q) = %d，应为 %d", item.left, item.right, got, item.want)
		}
	}
}

func TestAdaptArgsConvertsForEachKernel(t *testing.T) {
	input := []string{
		"--user-data-dir=/data/a", "--proxy-server=http://127.0.0.1:1080", "--fingerprint=42",
		"--disable-non-proxied-udp", "--fingerprint-touch-points=5", "--fingerprinting-canvas-image-data-noise",
		"--timezone=Asia/Tokyo", "--lang=ja-JP", "https://example.com/?a=--fingerprint",
	}
	want := map[string][]string{
		FingerprintChromium: input,
		// Cloak 会忽略不认识的参数，命令行原样保留。
		"cloak": input,
		"clearcote": {
			"--user-data-dir=/data/a", "--proxy-server=http://127.0.0.1:1080", "--fingerprint=42",
			"--webrtc-ip-handling-policy=disable_non_proxied_udp", "--fingerprint-max-touch-points=5",
			"--timezone=Asia/Tokyo", "--lang=ja-JP", "https://example.com/?a=--fingerprint",
		},
		"chromium": {
			"--user-data-dir=/data/a", "--proxy-server=http://127.0.0.1:1080",
			"--webrtc-ip-handling-policy=disable_non_proxied_udp",
			"--lang=ja-JP", "https://example.com/?a=--fingerprint",
		},
	}
	for id, expected := range want {
		if got := mustGet(t, id).AdaptArgs(input); !reflect.DeepEqual(got, expected) {
			t.Errorf("%s:\n实际 %q\n应为 %q", id, got, expected)
		}
	}
}

func TestAdaptArgsKeepsExplicitNativeArg(t *testing.T) {
	spec := mustGet(t, "clearcote")
	got := spec.AdaptArgs([]string{"--fingerprint-touch-points=5", "--fingerprint-max-touch-points=10"})
	if !reflect.DeepEqual(got, []string{"--fingerprint-max-touch-points=10"}) {
		t.Fatalf("用户按内核写法填写的参数应当优先，实际 %q", got)
	}
}

// 参数会经过“生成指纹参数”和“启动前转换”两道处理，所以重复转换必须得到同样的结果。
func TestAdaptArgsIsIdempotent(t *testing.T) {
	registry := NewRegistry()
	var all []string
	for _, spec := range registry.List() {
		for _, rule := range spec.Fingerprint.Args {
			all = append(all, rule.Name+"=1")
		}
	}
	for _, spec := range registry.List() {
		for _, arg := range all {
			once := spec.AdaptArgs([]string{arg})
			if twice := spec.AdaptArgs(once); !reflect.DeepEqual(once, twice) {
				t.Errorf("%s 对 %s 转换两次结果不同: %q -> %q", spec.ID, arg, once, twice)
			}
		}
	}
}

func TestDefaultArgsDropUnsupported(t *testing.T) {
	defaults := []string{"--fingerprint-brand=Chrome", "--disable-non-proxied-udp", "--fingerprinting-client-rects-noise", "--timezone=Asia/Shanghai"}
	for id, want := range map[string][]string{
		FingerprintChromium: defaults,
		"cloak":             {"--fingerprint-brand=Chrome"},
		"clearcote":         {"--fingerprint-brand=Chrome", "--disable-non-proxied-udp", "--timezone=Asia/Shanghai"},
		"chromium":          {"--disable-non-proxied-udp"},
	} {
		if got := mustGet(t, id).DefaultArgs(defaults); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: 实际 %q，应为 %q", id, got, want)
		}
	}
}

func rowFor(t *testing.T, plan Plan, input string) PlanRow {
	t.Helper()
	for _, row := range plan.Rows {
		if row.InputArg == input {
			return row
		}
	}
	t.Fatalf("矩阵里没有 %s: %+v", input, plan.Rows)
	return PlanRow{}
}

func TestPlanFingerprintSeed(t *testing.T) {
	cloak := mustGet(t, "cloak")
	for _, base := range []int{0, 1, 99999, 1234567890} {
		plan := cloak.PlanFingerprint(nil, "146.0.1", base, true)
		if len(plan.Args) != 1 || !strings.HasPrefix(plan.Args[0], "--fingerprint=") || len(plan.Args[0]) != len("--fingerprint=")+5 {
			t.Fatalf("Cloak 种子应为 10000-99999，实际 %q", plan.Args)
		}
	}
	if plan := cloak.PlanFingerprint([]string{"--fingerprint=7"}, "146.0.1", 5, true); !reflect.DeepEqual(plan.Args, []string{"--fingerprint=7"}) {
		t.Fatalf("不能覆盖用户填写的种子: %q", plan.Args)
	}
	if plan := cloak.PlanFingerprint(nil, "146.0.1", 5, false); len(plan.Args) != 0 || plan.Rows[0].Status != "pending" {
		t.Fatalf("没有实例 ID 时不生成种子: %+v", plan)
	}
	if plan := mustGet(t, "chromium").PlanFingerprint([]string{"--fingerprint=7"}, "150.0.1", 5, true); len(plan.Args) != 0 || len(plan.Warnings) == 0 {
		t.Fatalf("不能改指纹的内核不下发种子，并且要提醒: %+v", plan)
	}
}

func TestPlanFingerprintExplainsEachArg(t *testing.T) {
	cloak := mustGet(t, "cloak").PlanFingerprint([]string{"--timezone=Asia/Shanghai", "--fingerprint-gpu-vendor=NVIDIA", "--fingerprint-new-thing=1"}, "146.0.1", 1, true)
	if row := rowFor(t, cloak, "--timezone=Asia/Shanghai"); row.Status != "not_effective" || !strings.Contains(row.Note, "--fingerprint-timezone") || row.RuntimeArg == "" {
		t.Errorf("无效参数应说明替代写法并保持原样下发: %+v", row)
	}
	if row := rowFor(t, cloak, "--fingerprint-gpu-vendor=NVIDIA"); row.Status != "kept" {
		t.Errorf("支持的参数: %+v", row)
	}
	if row := rowFor(t, cloak, "--fingerprint-new-thing=1"); row.Status != "kept_unknown" {
		t.Errorf("没收录的参数应当标明: %+v", row)
	}
	clearcote := mustGet(t, "clearcote").PlanFingerprint([]string{"--disable-non-proxied-udp", "--disable-spoofing=font"}, "", 1, true)
	if row := rowFor(t, clearcote, "--disable-non-proxied-udp"); row.Status != "converted" || row.RuntimeArg != "--webrtc-ip-handling-policy=disable_non_proxied_udp" {
		t.Errorf("改名的参数: %+v", row)
	}
	if row := rowFor(t, clearcote, "--disable-spoofing=font"); row.Status != "removed" || row.RuntimeArg != "" {
		t.Errorf("不下发的参数: %+v", row)
	}
	if len(clearcote.Warnings) != 2 {
		t.Errorf("版本未知和存在无效参数都应提醒: %q", clearcote.Warnings)
	}
}

func TestExpectedValue(t *testing.T) {
	cloak := mustGet(t, "cloak")
	args := []string{"--fingerprint-timezone=Asia/Tokyo", "--lang=ja-JP", "--fingerprint-locale=en-US"}
	if value, ok := cloak.ExpectedValue("timezone", args); !ok || value != "Asia/Tokyo" {
		t.Errorf("时区 = %q, %v", value, ok)
	}
	if value, _ := cloak.ExpectedValue("language", args); value != "ja-JP" {
		t.Errorf("语言应优先取 --lang，实际 %q", value)
	}
	if value, ok := cloak.ExpectedValue("deviceMemory", args); !ok || value != "" {
		t.Errorf("没有配置时应返回空值: %q, %v", value, ok)
	}
	if _, ok := cloak.ExpectedValue("touchPoints", args); ok {
		t.Error("描述文件没有定义的字段应返回未定义")
	}
}

func TestEnvWhitelistAndMerge(t *testing.T) {
	accepted, rejected := mustGet(t, "cloak").SanitizeEnv([]string{"CLOAKBROWSER_LICENSE_KEY=a=b", "PATH=/evil", "bad", " ", "CLOAKBROWSER_=x"})
	if !reflect.DeepEqual(accepted, []string{"CLOAKBROWSER_LICENSE_KEY=a=b"}) || !reflect.DeepEqual(rejected, []string{"PATH", "bad", "CLOAKBROWSER_"}) {
		t.Errorf("accepted=%q rejected=%q", accepted, rejected)
	}
	if accepted, _ := mustGet(t, "chromium").SanitizeEnv([]string{"CLOAKBROWSER_LICENSE_KEY=a"}); len(accepted) != 0 {
		t.Error("不能接受其他内核的环境变量")
	}
	got := MergeEnv([]string{"Path=/usr/bin", "KEEP=1", "=C:=C:\\"}, []string{"PATH=/new", "ADD=2"})
	if want := []string{"KEEP=1", "=C:=C:\\", "PATH=/new", "ADD=2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("MergeEnv = %q，应为 %q", got, want)
	}
}

func TestPrepareLaunch(t *testing.T) {
	launch, err := mustGet(t, "cloak").PrepareLaunch("/k/chrome", []string{"--a"}, nil)
	if err != nil || launch.Path != "/k/chrome" || launch.Env != nil {
		t.Fatalf("没有环境变量时应直接继承: %+v, %v", launch, err)
	}
	launch, _ = mustGet(t, "cloak").PrepareLaunch("/k/chrome", nil, []string{"CLOAKBROWSER_CACHE_DIR=/c"})
	if !slices.Contains(launch.Env, "CLOAKBROWSER_CACHE_DIR=/c") || len(launch.Env) < 2 {
		t.Fatalf("环境变量没有合并: %d 条", len(launch.Env))
	}

	dir := t.TempDir()
	spec, err := Parse([]byte(`{"id":"fox","name":"Fox","protocol":"juggler","executable":{"linux":["fox"],"darwin":["fox"],"windows":["fox.exe"]},
		"adapter":{"linux":"run","darwin":"run","windows":"run"},"fingerprint":{"mode":"none"}}`))
	if err != nil {
		t.Fatal(err)
	}
	spec.Dir = dir
	if _, err := spec.PrepareLaunch("/k/fox", nil, nil); err == nil {
		t.Fatal("适配器不存在时应当报错")
	}
	writeExecutable(t, filepath.Join(dir, "run"), "x")
	launch, err = spec.PrepareLaunch("/k/fox", []string{"--remote-debugging-port=1"}, nil)
	if err != nil || launch.Path != filepath.Join(dir, "run") || !slices.Contains(launch.Env, EnvKernelExecutable+"=/k/fox") {
		t.Fatalf("应当启动适配器并告诉它浏览器在哪: %+v, %v", launch.Path, err)
	}
}

func TestStoreRemembersByVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "capabilities.json")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if store.Unsupported("cloak", "146", CapExtensions) {
		t.Fatal("没检测过不能当成不支持")
	}
	if err := store.Observe("cloak", "146", CapExtensions, Result{Status: StatusUnsupported}); err != nil {
		t.Fatal(err)
	}
	if err := store.Observe("cloak", "", CapExtensions, Result{Status: StatusUnsupported}); err != nil {
		t.Fatal(err)
	}
	store, err = OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if !store.Unsupported("cloak", "146", CapExtensions) {
		t.Fatal("重启后应当记得结论")
	}
	if store.Unsupported("cloak", "159", CapExtensions) || store.Unsupported("cloak", "", CapExtensions) {
		t.Fatal("旧版本的结论不能用到新版本上")
	}
	if err := store.Save(Report{Kernel: "cloak", Version: "146", Results: map[Capability]Result{CapExtensions: {Status: StatusFailed}}}); err != nil {
		t.Fatal(err)
	}
	if store.Unsupported("cloak", "146", CapExtensions) {
		t.Fatal("检测失败不能当成不支持")
	}
	if err := os.WriteFile(path, []byte("{broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	if store, err = OpenStore(path); err == nil || store == nil {
		t.Fatal("记录损坏时应当报错，但仍要能继续使用")
	}
	var missing *Store
	if missing.Unsupported("cloak", "146", CapExtensions) || missing.Observe("cloak", "146", CapExtensions, Result{}) != nil {
		t.Fatal("没有打开记录时应当照常工作")
	}
}
