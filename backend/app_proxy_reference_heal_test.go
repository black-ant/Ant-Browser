package backend

import (
	"path/filepath"
	"strings"
	"testing"

	"ant-chrome/backend/internal/browser"
	"ant-chrome/backend/internal/config"
	"ant-chrome/backend/internal/database"
)

func TestBindProfileToProxyClearsProxyBindError(t *testing.T) {
	profile := &browser.Profile{
		ProfileId:      "p1",
		ProxyMode:      browser.ProxyModeFixed,
		ProxyId:        "gone",
		ProxyBindError: "代理绑定已清理：旧节点已删除",
	}
	proxy := browser.Proxy{ProxyId: "p2", ProxyName: "新节点", ProxyConfig: "socks5://127.0.0.1:1080"}

	changed := browser.BindProfileToProxy(profile, proxy, true)

	if !changed {
		t.Fatal("期望绑定变更")
	}
	if profile.ProxyBindError != "" {
		t.Fatalf("重新绑定后应清除 proxyBindError: %q", profile.ProxyBindError)
	}
	if profile.ProxyId != "p2" {
		t.Fatalf("ProxyId = %q", profile.ProxyId)
	}
}

func TestHealBindErrorPrefix(t *testing.T) {
	if !strings.Contains(proxyBindClearedPrefix, "代理绑定已清理") {
		t.Fatalf("错误文案前缀不正确: %q", proxyBindClearedPrefix)
	}
}

func TestHealFetchProxyOnlyClearsRowWithInvalidFetchID(t *testing.T) {
	app := &App{}
	pool := []BrowserProxy{
		{
			ProxyId:                "proxy-a",
			SourceID:               "src-1",
			SourceURL:              "https://sub.example.com/list",
			ProxyName:              "节点A",
			SourceFetchProxyID:     "gone-proxy",
			SourceLastRefreshError: "",
		},
		{
			ProxyId:                "proxy-b",
			SourceID:               "src-1",
			SourceURL:              "https://sub.example.com/list",
			ProxyName:              "节点B",
			SourceFetchProxyID:     "proxy-a",
			SourceLastRefreshError: "",
		},
	}

	cleared, changed := app.healFetchProxyReferences(pool)

	if cleared != 1 || !changed {
		t.Fatalf("cleared=%d changed=%v", cleared, changed)
	}
	if pool[0].SourceFetchProxyID != "" || pool[0].SourceLastRefreshError == "" {
		t.Fatalf("失效行应清空并写错误: %+v", pool[0])
	}
	if pool[1].SourceFetchProxyID != "proxy-a" || pool[1].SourceLastRefreshError != "" {
		t.Fatalf("同源有效行不应被误清或写假错误: %+v", pool[1])
	}
}

func TestClearProfileProxyBindingClearsBindError(t *testing.T) {
	profile := &browser.Profile{
		ProxyMode:      browser.ProxyModeDynamic,
		ProxyBindError: "代理绑定已清理：旧节点已删除",
	}
	if !browser.ClearProfileProxyBinding(profile) {
		t.Fatal("期望清理变更")
	}
	if profile.ProxyBindError != "" {
		t.Fatalf("动态模式切换后应清除历史错误: %q", profile.ProxyBindError)
	}
}

func newProxyHealTestApp(t *testing.T, proxies []browser.Proxy, profiles map[string]*browser.Profile) *App {
	t.Helper()
	root := t.TempDir()
	db, err := database.NewDB(filepath.Join(root, "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(); err != nil {
		t.Fatal(err)
	}
	cfg := config.DefaultConfig()
	app := NewApp(root)
	app.config = cfg
	app.browserMgr = browser.NewManager(cfg, root)
	app.browserMgr.ProxyDAO = browser.NewSQLiteProxyDAO(db.GetConn())
	if err := app.browserMgr.ProxyDAO.ReplaceAll(proxies); err != nil {
		t.Fatal(err)
	}
	for id, profile := range profiles {
		app.browserMgr.Profiles[id] = profile
	}
	return app
}

func TestHealProfileProxyBindingsRestoresClearedBindingByName(t *testing.T) {
	profile := &browser.Profile{
		ProfileId:      "p1",
		ProfileName:    "实例1",
		ProxyMode:      browser.ProxyModeFixed,
		ProxyBindName:  "HK-01",
		ProxyBindError: "代理绑定已清理：代理「HK-01」已删除或不可用，绑定已清理，请重新选择代理（不会自动改为直连）",
	}
	app := newProxyHealTestApp(t, []browser.Proxy{
		{ProxyId: "proxy-new", ProxyName: "HK-01", ProxyConfig: "socks5://127.0.0.1:1080"},
	}, map[string]*browser.Profile{"p1": profile})

	if cleared := app.healProfileProxyBindings(); cleared != 0 {
		t.Fatalf("cleared = %d, want 0", cleared)
	}
	if profile.ProxyId != "proxy-new" {
		t.Fatalf("同名代理重新导入后应恢复绑定，ProxyId = %q", profile.ProxyId)
	}
	if profile.ProxyConfig != "socks5://127.0.0.1:1080" {
		t.Fatalf("ProxyConfig = %q", profile.ProxyConfig)
	}
	if profile.ProxyBindError != "" {
		t.Fatalf("恢复绑定后应清除失效错误: %q", profile.ProxyBindError)
	}
}

func TestHealProfileProxyBindingsKeepsClearedStateWhenNameMissing(t *testing.T) {
	profile := &browser.Profile{
		ProfileId:      "p1",
		ProfileName:    "实例1",
		ProxyMode:      browser.ProxyModeFixed,
		ProxyBindName:  "HK-01",
		ProxyBindError: "代理绑定已清理：代理「HK-01」已删除或不可用，绑定已清理，请重新选择代理（不会自动改为直连）",
	}
	app := newProxyHealTestApp(t, []browser.Proxy{
		{ProxyId: "proxy-other", ProxyName: "SG-02", ProxyConfig: "socks5://127.0.0.1:2080"},
	}, map[string]*browser.Profile{"p1": profile})

	if cleared := app.healProfileProxyBindings(); cleared != 0 {
		t.Fatalf("cleared = %d, want 0", cleared)
	}
	if profile.ProxyId != "" {
		t.Fatalf("找不到同名代理时不应误绑，ProxyId = %q", profile.ProxyId)
	}
	if !strings.Contains(profile.ProxyBindError, "已删除或不可用") {
		t.Fatalf("找不到同名代理时应保留需重选错误: %q", profile.ProxyBindError)
	}
}

func TestSaveBrowserProxiesRebindsClearedProfileAfterSameNameReimport(t *testing.T) {
	profile := &browser.Profile{
		ProfileId:      "p1",
		ProfileName:    "实例1",
		ProxyMode:      browser.ProxyModeFixed,
		ProxyBindName:  "HK-01",
		ProxyBindError: "代理绑定已清理：代理「HK-01」已删除或不可用，绑定已清理，请重新选择代理（不会自动改为直连）",
	}
	app := newProxyHealTestApp(t, []browser.Proxy{{ProxyId: "__direct__", ProxyName: "直连（不走代理）", ProxyConfig: "direct://"}},
		map[string]*browser.Profile{"p1": profile})

	if err := app.SaveBrowserProxies([]BrowserProxy{
		{ProxyId: "proxy-new", ProxyName: "HK-01", ProxyConfig: "socks5://127.0.0.1:1080"},
	}); err != nil {
		t.Fatal(err)
	}
	if profile.ProxyId != "proxy-new" || profile.ProxyBindError != "" {
		t.Fatalf("重新同名导入后应恢复实例绑定: id=%q err=%q", profile.ProxyId, profile.ProxyBindError)
	}
}
