package backend

import (
	"ant-chrome/backend/internal/browser"
	"ant-chrome/backend/internal/config"
	"ant-chrome/backend/internal/database"
	"path/filepath"
	"testing"
	"time"
)

func newVirtualGroupHealthTestApp(t *testing.T) *App {
	t.Helper()
	db, err := database.NewDB(filepath.Join(t.TempDir(), "virtual-group-health.db"))
	if err != nil {
		t.Fatalf("NewDB returned error: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(); err != nil {
		t.Fatalf("Migrate returned error: %v", err)
	}

	app := NewApp(t.TempDir())
	app.config = config.DefaultConfig()
	app.config.ProxyCheck.VirtualGroupHealthEnabled = boolPtrForTest(true)
	app.browserMgr = browser.NewManager(app.config, app.appRoot)
	app.browserMgr.ProxyDAO = browser.NewSQLiteProxyDAO(db.GetConn())
	app.browserMgr.ProxyVirtualGroupDAO = browser.NewSQLiteProxyVirtualGroupDAO(db.GetConn())
	app.browserMgr.ProxyVirtualGroupMemberStateDAO = browser.NewSQLiteProxyVirtualGroupMemberStateDAO(db.GetConn())
	return app
}

func boolPtrForTest(value bool) *bool {
	v := value
	return &v
}

func seedMemberState(t *testing.T, app *App, groupID string, proxyID string, state browser.MemberHealthState) {
	t.Helper()
	if err := app.browserMgr.ProxyVirtualGroupMemberStateDAO.Upsert(browser.ProxyVirtualGroupMemberState{
		GroupId:           groupID,
		ProxyId:           proxyID,
		State:             state,
		LastConnectorType: app.defaultProxyConnectorType(),
	}); err != nil {
		t.Fatalf("seed member state failed: %v", err)
	}
}

func TestSelectVirtualDynamicBrowserProxyCandidates(t *testing.T) {
	testedAt := time.Now().Format(time.RFC3339)
	proxies := []BrowserProxy{
		{ProxyId: "proxy-slow", ProxyConfig: "http://slow:8080", LastTestOk: true, LastTestedAt: testedAt, LastLatencyMs: 300, LastTestConnectorType: config.BrowserConnectorXray},
		{ProxyId: "proxy-failed", ProxyConfig: "http://failed:8080", LastTestOk: false, LastTestedAt: testedAt, LastLatencyMs: 10, LastTestConnectorType: config.BrowserConnectorXray},
		{ProxyId: "proxy-fast", ProxyConfig: "http://fast:8080", LastTestOk: true, LastTestedAt: testedAt, LastLatencyMs: 100, LastTestConnectorType: config.BrowserConnectorXray},
	}
	group := browser.ProxyVirtualGroup{MemberProxyIds: []string{"proxy-slow", "proxy-failed", "proxy-fast"}}
	candidates, allDegraded := NewApp("").selectVirtualDynamicBrowserProxyCandidates(proxies, group, defaultDynamicProxyMaxTestAge, nil)
	if allDegraded {
		t.Fatal("未启用降级过滤时不应标记全部降级")
	}
	if len(candidates) != 2 || candidates[0].ProxyId != "proxy-fast" || candidates[1].ProxyId != "proxy-slow" {
		t.Fatalf("virtual candidates = %#v, want healthy members ordered by latency", candidates)
	}
}

func TestVirtualProxyGroupRoundRobinAdvancesAfterSelection(t *testing.T) {
	app := NewApp("")
	group := browser.ProxyVirtualGroup{
		GroupId:        "virtual-1",
		GroupName:      "round-robin",
		Strategy:       browser.ProxyVirtualGroupStrategyRoundRobin,
		MemberProxyIds: []string{"proxy-a", "proxy-b", "proxy-c"},
	}
	proxies := []BrowserProxy{
		{ProxyId: "proxy-a"},
		{ProxyId: "proxy-b"},
		{ProxyId: "proxy-c"},
	}
	key := proxyVirtualGroupCursorKey(group.GroupId, group.GroupName)

	firstOrder, memberIDs := app.orderVirtualProxyCandidates(key, group, proxies, proxies)
	if firstOrder[0].ProxyId != "proxy-a" {
		t.Fatalf("first selected member = %q, want proxy-a", firstOrder[0].ProxyId)
	}
	app.commitVirtualProxyCursor(key, firstOrder[0].ProxyId, memberIDs, proxies)
	secondOrder, _ := app.orderVirtualProxyCandidates(key, group, proxies, proxies)
	if secondOrder[0].ProxyId != "proxy-b" {
		t.Fatalf("second selected member = %q, want proxy-b", secondOrder[0].ProxyId)
	}
}

func TestStickyVirtualProxyGroupKeepsMemberAndFallsForwardWhenUnavailable(t *testing.T) {
	app := NewApp("")
	group := browser.ProxyVirtualGroup{
		GroupId:         "virtual-2",
		GroupName:       "sticky",
		Strategy:        browser.ProxyVirtualGroupStrategySticky,
		SelectedProxyId: "proxy-b",
		MemberProxyIds:  []string{"proxy-a", "proxy-b", "proxy-c"},
	}
	allProxies := []BrowserProxy{{ProxyId: "proxy-a"}, {ProxyId: "proxy-b"}, {ProxyId: "proxy-c"}}
	key := proxyVirtualGroupCursorKey(group.GroupId, group.GroupName)

	stickyOrder, _ := app.orderVirtualProxyCandidates(key, group, allProxies, allProxies)
	if stickyOrder[0].ProxyId != "proxy-b" {
		t.Fatalf("sticky selected member = %q, want proxy-b", stickyOrder[0].ProxyId)
	}

	availableProxies := []BrowserProxy{{ProxyId: "proxy-a"}, {ProxyId: "proxy-c"}}
	fallbackOrder, _ := app.orderVirtualProxyCandidates(key, group, availableProxies, allProxies)
	if fallbackOrder[0].ProxyId != "proxy-c" {
		t.Fatalf("sticky fallback member = %q, want next member proxy-c", fallbackOrder[0].ProxyId)
	}
}

// 固定绑定虚拟分组：round_robin 每次启动轮询下一个成员。
func TestPickVirtualGroupStartProxyRoundRobin(t *testing.T) {
	app := NewApp("")
	group := browser.ProxyVirtualGroup{
		GroupId:        "vg-fixed-1",
		GroupName:      "fixed-rr",
		Strategy:       browser.ProxyVirtualGroupStrategyRoundRobin,
		MemberProxyIds: []string{"proxy-a", "proxy-b"},
	}
	proxies := []BrowserProxy{
		{ProxyId: "proxy-a", ProxyConfig: "http://a:8080"},
		{ProxyId: "proxy-b", ProxyConfig: "http://b:8080"},
	}

	firstID, firstConfig, ok := app.pickVirtualGroupStartProxy(group, proxies, "profile-1")
	if !ok || firstID != "proxy-a" || firstConfig != "http://a:8080" {
		t.Fatalf("first pick = (%q,%q,%v), want proxy-a", firstID, firstConfig, ok)
	}
	secondID, _, ok := app.pickVirtualGroupStartProxy(group, proxies, "profile-2")
	if !ok || secondID != "proxy-b" {
		t.Fatalf("second pick = (%q,%v), want proxy-b", secondID, ok)
	}
	thirdID, _, ok := app.pickVirtualGroupStartProxy(group, proxies, "profile-3")
	if !ok || thirdID != "proxy-a" {
		t.Fatalf("third pick = (%q,%v), want proxy-a", thirdID, ok)
	}
}

// sticky 策略固定使用 selectedProxyId 成员。
func TestPickVirtualGroupStartProxySticky(t *testing.T) {
	app := NewApp("")
	group := browser.ProxyVirtualGroup{
		GroupId:         "vg-fixed-2",
		GroupName:       "fixed-sticky",
		Strategy:        browser.ProxyVirtualGroupStrategySticky,
		SelectedProxyId: "proxy-b",
		MemberProxyIds:  []string{"proxy-a", "proxy-b"},
	}
	proxies := []BrowserProxy{
		{ProxyId: "proxy-a", ProxyConfig: "http://a:8080"},
		{ProxyId: "proxy-b", ProxyConfig: "http://b:8080"},
	}
	for i := 0; i < 3; i++ {
		memberID, _, ok := app.pickVirtualGroupStartProxy(group, proxies, "profile-sticky")
		if !ok || memberID != "proxy-b" {
			t.Fatalf("sticky pick #%d = (%q,%v), want proxy-b", i, memberID, ok)
		}
	}
}

// 成员配置为空的代理不参与固定绑定选择。
func TestPickVirtualGroupStartProxySkipsEmptyConfig(t *testing.T) {
	app := NewApp("")
	group := browser.ProxyVirtualGroup{
		GroupId:        "vg-fixed-3",
		GroupName:      "fixed-empty",
		MemberProxyIds: []string{"proxy-empty", "proxy-ok"},
	}
	proxies := []BrowserProxy{
		{ProxyId: "proxy-empty", ProxyConfig: ""},
		{ProxyId: "proxy-ok", ProxyConfig: "http://ok:8080"},
	}
	memberID, config, ok := app.pickVirtualGroupStartProxy(group, proxies, "profile-empty")
	if !ok || memberID != "proxy-ok" || config != "http://ok:8080" {
		t.Fatalf("pick = (%q,%q,%v), want proxy-ok", memberID, config, ok)
	}
}

// 虚拟分组无可用成员时返回 false（实例启动会报错而非静默直连）。
func TestPickVirtualGroupStartProxyNoMembers(t *testing.T) {
	app := NewApp("")
	group := browser.ProxyVirtualGroup{GroupId: "vg-fixed-4", GroupName: "empty", MemberProxyIds: []string{"missing"}}
	proxies := []BrowserProxy{{ProxyId: "proxy-a", ProxyConfig: "http://a:8080"}}
	if _, _, ok := app.pickVirtualGroupStartProxy(group, proxies, "profile-none"); ok {
		t.Fatal("expected false when no member exists")
	}
}

// 测速目标解析：实体代理 ID 原样返回，虚拟分组 ID 解析为成员。
func TestResolveVirtualGroupSpeedTestTarget(t *testing.T) {
	app := NewApp("")
	proxies := []BrowserProxy{
		{ProxyId: "proxy-a", ProxyConfig: "http://a:8080"},
		{ProxyId: "proxy-b", ProxyConfig: "http://b:8080"},
	}
	if id, ok := app.resolveVirtualGroupSpeedTestTarget("proxy-a", proxies); ok || id != "" {
		t.Fatalf("实体代理不应被解析: (%q,%v)", id, ok)
	}
	if id, ok := app.resolveVirtualGroupSpeedTestTarget("unknown", proxies); ok || id != "" {
		t.Fatalf("未知 ID 不应被解析: (%q,%v)", id, ok)
	}
}

// 固定绑定优先在测速健康的成员间轮询，跳过已失效成员。
func TestPickVirtualGroupStartProxyPrefersHealthyMembers(t *testing.T) {
	app := NewApp("")
	testedAt := time.Now().Format(time.RFC3339)
	group := browser.ProxyVirtualGroup{
		GroupId:        "vg-healthy",
		GroupName:      "healthy",
		Strategy:       browser.ProxyVirtualGroupStrategyRoundRobin,
		MemberProxyIds: []string{"proxy-dead", "proxy-alive"},
	}
	proxies := []BrowserProxy{
		{ProxyId: "proxy-dead", ProxyConfig: "http://dead:8080", LastTestOk: false, LastTestedAt: testedAt, LastLatencyMs: 0, LastTestConnectorType: config.BrowserConnectorXray},
		{ProxyId: "proxy-alive", ProxyConfig: "http://alive:8080", LastTestOk: true, LastTestedAt: testedAt, LastLatencyMs: 120, LastTestConnectorType: config.BrowserConnectorXray},
	}
	for i := 0; i < 3; i++ {
		memberID, _, ok := app.pickVirtualGroupStartProxy(group, proxies, "profile-healthy")
		if !ok || memberID != "proxy-alive" {
			t.Fatalf("pick #%d = (%q,%v), want proxy-alive（应跳过失效成员）", i, memberID, ok)
		}
	}
}

// 全部成员都无健康记录时，仍退回配置非空成员（可启动，由实例启动校验兜底）。
func TestPickVirtualGroupStartProxyFallsBackWhenNoHealthy(t *testing.T) {
	app := NewApp("")
	group := browser.ProxyVirtualGroup{
		GroupId:        "vg-no-healthy",
		GroupName:      "no-healthy",
		MemberProxyIds: []string{"proxy-a"},
	}
	proxies := []BrowserProxy{{ProxyId: "proxy-a", ProxyConfig: "http://a:8080"}}
	if memberID, _, ok := app.pickVirtualGroupStartProxy(group, proxies, "profile-fallback"); !ok || memberID != "proxy-a" {
		t.Fatalf("无健康记录时应退回普通成员: (%q,%v)", memberID, ok)
	}
}

// 已降级成员不得进入启动候选。
func TestVirtualGroupDegradedMemberExcludedFromStart(t *testing.T) {
	app := newVirtualGroupHealthTestApp(t)
	testedAt := time.Now().Format(time.RFC3339)
	group := browser.ProxyVirtualGroup{
		GroupId:        "vg-degraded",
		GroupName:      "降级排除",
		MemberProxyIds: []string{"proxy-a", "proxy-b"},
	}
	proxies := []BrowserProxy{
		{ProxyId: "proxy-a", ProxyConfig: "http://a:8080", LastTestOk: true, LastTestedAt: testedAt, LastLatencyMs: 80, LastTestConnectorType: config.BrowserConnectorXray},
		{ProxyId: "proxy-b", ProxyConfig: "http://b:8080", LastTestOk: true, LastTestedAt: testedAt, LastLatencyMs: 90, LastTestConnectorType: config.BrowserConnectorXray},
	}
	seedMemberState(t, app, group.GroupId, "proxy-a", browser.MemberStateDegraded)

	candidates := app.pickVirtualGroupStartProxies(group, proxies, "profile-degraded")
	if candidates.allDegraded {
		t.Fatal("存在健康成员时不应标记全部降级")
	}
	if len(candidates.ordered) != 1 || candidates.ordered[0].ProxyId != "proxy-b" {
		t.Fatalf("candidates = %#v, want 仅 proxy-b", candidates.ordered)
	}
}

// 全组降级时直接拒绝，不再兜底。
func TestVirtualGroupAllDegradedRejectsStart(t *testing.T) {
	app := newVirtualGroupHealthTestApp(t)
	testedAt := time.Now().Format(time.RFC3339)
	group := browser.ProxyVirtualGroup{
		GroupId:        "vg-all-degraded",
		GroupName:      "全组降级",
		MemberProxyIds: []string{"proxy-a", "proxy-b"},
	}
	proxies := []BrowserProxy{
		{ProxyId: "proxy-a", ProxyConfig: "http://a:8080", LastTestOk: true, LastTestedAt: testedAt, LastLatencyMs: 80, LastTestConnectorType: config.BrowserConnectorXray},
		{ProxyId: "proxy-b", ProxyConfig: "http://b:8080", LastTestOk: true, LastTestedAt: testedAt, LastLatencyMs: 90, LastTestConnectorType: config.BrowserConnectorXray},
	}
	seedMemberState(t, app, group.GroupId, "proxy-a", browser.MemberStateDegraded)
	seedMemberState(t, app, group.GroupId, "proxy-b", browser.MemberStateDegraded)

	candidates := app.pickVirtualGroupStartProxies(group, proxies, "profile-all-degraded")
	if !candidates.allDegraded {
		t.Fatal("全组降级必须标记 allDegraded")
	}
	if !candidates.empty() {
		t.Fatalf("全组降级不应返回候选，实际 %#v", candidates.ordered)
	}
	if _, _, ok := app.pickVirtualGroupStartProxy(group, proxies, "profile-all-degraded"); ok {
		t.Fatal("全组降级时 pickVirtualGroupStartProxy 必须返回 false")
	}
}

// sticky 策略：偏好节点健康时优先于当前选中节点（用于恢复后回切）。
func TestVirtualGroupStickyPrefersPreferredMember(t *testing.T) {
	app := newVirtualGroupHealthTestApp(t)
	testedAt := time.Now().Format(time.RFC3339)
	group := browser.ProxyVirtualGroup{
		GroupId:          "vg-preferred",
		GroupName:        "偏好回切",
		Strategy:         browser.ProxyVirtualGroupStrategySticky,
		SelectedProxyId:  "proxy-a",
		PreferredProxyId: "proxy-b",
		MemberProxyIds:   []string{"proxy-a", "proxy-b"},
	}
	proxies := []BrowserProxy{
		{ProxyId: "proxy-a", ProxyConfig: "http://a:8080", LastTestOk: true, LastTestedAt: testedAt, LastLatencyMs: 80, LastTestConnectorType: config.BrowserConnectorXray},
		{ProxyId: "proxy-b", ProxyConfig: "http://b:8080", LastTestOk: true, LastTestedAt: testedAt, LastLatencyMs: 90, LastTestConnectorType: config.BrowserConnectorXray},
	}
	seedMemberState(t, app, group.GroupId, "proxy-a", browser.MemberStateHealthy)
	seedMemberState(t, app, group.GroupId, "proxy-b", browser.MemberStateHealthy)

	candidates := app.pickVirtualGroupStartProxies(group, proxies, "profile-preferred")
	if len(candidates.ordered) == 0 || candidates.ordered[0].ProxyId != "proxy-b" {
		t.Fatalf("sticky 首选 = %#v, want proxy-b（偏好节点优先）", candidates.ordered)
	}
}

// 动态代理候选池排除已降级成员。
func TestSelectVirtualDynamicCandidatesExcludesDegraded(t *testing.T) {
	testedAt := time.Now().Format(time.RFC3339)
	proxies := []BrowserProxy{
		{ProxyId: "proxy-a", ProxyConfig: "http://a:8080", LastTestOk: true, LastTestedAt: testedAt, LastLatencyMs: 80, LastTestConnectorType: config.BrowserConnectorXray},
		{ProxyId: "proxy-b", ProxyConfig: "http://b:8080", LastTestOk: true, LastTestedAt: testedAt, LastLatencyMs: 90, LastTestConnectorType: config.BrowserConnectorXray},
	}
	group := browser.ProxyVirtualGroup{MemberProxyIds: []string{"proxy-a", "proxy-b"}}
	states := map[string]browser.ProxyVirtualGroupMemberState{
		"proxy-a": {ProxyId: "proxy-a", State: browser.MemberStateDegraded, LastConnectorType: config.BrowserConnectorXray},
	}

	candidates, allDegraded := NewApp("").selectVirtualDynamicBrowserProxyCandidates(proxies, group, defaultDynamicProxyMaxTestAge, states)
	if allDegraded {
		t.Fatal("仍有健康成员时不应标记全部降级")
	}
	if len(candidates) != 1 || candidates[0].ProxyId != "proxy-b" {
		t.Fatalf("candidates = %#v, want 仅 proxy-b", candidates)
	}
}

// 全组降级时动态代理直接拒绝，不再兜底。
func TestSelectVirtualDynamicCandidatesRejectsAllDegraded(t *testing.T) {
	testedAt := time.Now().Format(time.RFC3339)
	proxies := []BrowserProxy{
		{ProxyId: "proxy-a", ProxyConfig: "http://a:8080", LastTestOk: true, LastTestedAt: testedAt, LastLatencyMs: 80, LastTestConnectorType: config.BrowserConnectorXray},
		{ProxyId: "proxy-b", ProxyConfig: "http://b:8080", LastTestOk: true, LastTestedAt: testedAt, LastLatencyMs: 90, LastTestConnectorType: config.BrowserConnectorXray},
	}
	group := browser.ProxyVirtualGroup{MemberProxyIds: []string{"proxy-a", "proxy-b"}}
	states := map[string]browser.ProxyVirtualGroupMemberState{
		"proxy-a": {ProxyId: "proxy-a", State: browser.MemberStateDegraded, LastConnectorType: config.BrowserConnectorXray},
		"proxy-b": {ProxyId: "proxy-b", State: browser.MemberStateDegraded, LastConnectorType: config.BrowserConnectorXray},
	}

	candidates, allDegraded := NewApp("").selectVirtualDynamicBrowserProxyCandidates(proxies, group, defaultDynamicProxyMaxTestAge, states)
	if !allDegraded {
		t.Fatal("全组降级必须标记 allDegraded")
	}
	if len(candidates) != 0 {
		t.Fatalf("全组降级不应返回候选，实际 %d 个", len(candidates))
	}
}

// 切换连接栈后，其他栈留下的健康状态不得被采信。
func TestVirtualGroupStateIgnoredAcrossConnectorStack(t *testing.T) {
	app := newVirtualGroupHealthTestApp(t)
	group := browser.ProxyVirtualGroup{
		GroupId:        "vg-cross-stack",
		GroupName:      "跨栈失效",
		MemberProxyIds: []string{"proxy-a"},
	}
	candidate := BrowserProxy{ProxyId: "proxy-a", ProxyConfig: "http://a:8080", LastTestOk: false, LastLatencyMs: -1}

	upsert := func(connectorType string) {
		t.Helper()
		if err := app.browserMgr.ProxyVirtualGroupMemberStateDAO.Upsert(browser.ProxyVirtualGroupMemberState{
			GroupId:           group.GroupId,
			ProxyId:           "proxy-a",
			State:             browser.MemberStateHealthy,
			LastConnectorType: connectorType,
		}); err != nil {
			t.Fatalf("seed state failed: %v", err)
		}
	}

	upsert("mihomo")
	if app.virtualGroupMemberUsable(candidate, app.virtualGroupMemberStates(group.GroupId)) {
		t.Fatal("其他连接栈留下的健康状态不应被采信")
	}

	upsert("xray")
	if !app.virtualGroupMemberUsable(candidate, app.virtualGroupMemberStates(group.GroupId)) {
		t.Fatal("当前连接栈下的健康状态应被采信")
	}
}

// 固定分组兜底：只有降级成员时不重试，未观测/疑似成员才允许旧逻辑重试。
func TestPickVirtualGroupStartProxiesDoesNotRetryDegradedMembers(t *testing.T) {
	app := newVirtualGroupHealthTestApp(t)
	testedAt := time.Now().Format(time.RFC3339)
	proxies := []BrowserProxy{
		{ProxyId: "proxy-a", ProxyName: "A", ProxyConfig: "http://a:8080", LastTestOk: true, LastTestedAt: testedAt, LastLatencyMs: 80, LastTestConnectorType: config.BrowserConnectorXray},
		{ProxyId: "proxy-b", ProxyName: "B", ProxyConfig: "http://b:8080", LastTestOk: false, LastTestedAt: testedAt, LastLatencyMs: -1, LastTestConnectorType: config.BrowserConnectorXray},
	}
	group := browser.ProxyVirtualGroup{GroupId: "vg-retry", GroupName: "retry", MemberProxyIds: []string{"proxy-a", "proxy-b"}}
	seedMemberState(t, app, group.GroupId, "proxy-a", browser.MemberStateDegraded)

	candidates := app.pickVirtualGroupStartProxies(group, proxies, "profile-retry")
	if candidates.empty() || candidates.allDegraded {
		t.Fatalf("候选 = %#v, want 仅保留未观测的 proxy-b", candidates)
	}
	if len(candidates.ordered) != 1 || candidates.ordered[0].ProxyId != "proxy-b" {
		t.Fatalf("ordered = %#v, want [proxy-b]", candidates.ordered)
	}

	// 全部明确降级 → 直接拒绝，不再兜底。
	seedMemberState(t, app, group.GroupId, "proxy-b", browser.MemberStateDegraded)
	allDegraded := app.pickVirtualGroupStartProxies(group, proxies, "profile-retry")
	if !allDegraded.allDegraded || !allDegraded.empty() {
		t.Fatalf("全部降级时 = %#v, want allDegraded 且无候选", allDegraded)
	}
}

// 成员测速结果过期/失败时，全组降级仍必须按“全部降级”拒绝。
func TestSelectVirtualDynamicCandidatesAllDegradedIgnoresTestFreshness(t *testing.T) {
	testedAt := time.Now().Format(time.RFC3339)
	proxies := []BrowserProxy{
		{ProxyId: "proxy-a", ProxyConfig: "http://a:8080", LastTestOk: false, LastTestedAt: testedAt, LastLatencyMs: -1, LastTestConnectorType: config.BrowserConnectorXray},
		{ProxyId: "proxy-b", ProxyConfig: "http://b:8080", LastTestOk: false, LastTestedAt: testedAt, LastLatencyMs: -1, LastTestConnectorType: config.BrowserConnectorXray},
	}
	group := browser.ProxyVirtualGroup{MemberProxyIds: []string{"proxy-a", "proxy-b"}}
	states := map[string]browser.ProxyVirtualGroupMemberState{
		"proxy-a": {ProxyId: "proxy-a", State: browser.MemberStateDegraded, LastConnectorType: config.BrowserConnectorXray},
		"proxy-b": {ProxyId: "proxy-b", State: browser.MemberStateRecovering, LastConnectorType: config.BrowserConnectorXray},
	}

	candidates, allDegraded := NewApp("").selectVirtualDynamicBrowserProxyCandidates(proxies, group, defaultDynamicProxyMaxTestAge, states)
	if !allDegraded {
		t.Fatal("所有成员都明确降级时，测速结果不新鲜也必须标记全组降级")
	}
	if len(candidates) != 0 {
		t.Fatalf("candidates = %#v, want empty", candidates)
	}
}

// 非粘性（round_robin）：已占用成员被整体排到空闲成员之后，且保留策略相对顺序。
func TestOrderVirtualProxyCandidatesPrefersUnusedRoundRobin(t *testing.T) {
	app := NewApp("")
	group := browser.ProxyVirtualGroup{
		GroupId:        "vg-unused-rr",
		GroupName:      "unused-rr",
		Strategy:       browser.ProxyVirtualGroupStrategyRoundRobin,
		MemberProxyIds: []string{"proxy-a", "proxy-b", "proxy-c", "proxy-d"},
	}
	allProxies := []BrowserProxy{
		{ProxyId: "proxy-a"}, {ProxyId: "proxy-b"}, {ProxyId: "proxy-c"}, {ProxyId: "proxy-d"},
	}
	// proxy-a 与 proxy-c 正被其他实例占用。
	app.bindProfileProxyBridge("other-1", newProfileProxyBridgeRef("xray", "key-a", "proxy-a", config.BrowserConnectorXray))
	app.bindProfileProxyBridge("other-2", newProfileProxyBridgeRef("xray", "key-c", "proxy-c", config.BrowserConnectorXray))

	key := proxyVirtualGroupCursorKey(group.GroupId, group.GroupName)
	ordered, _ := app.orderVirtualProxyCandidates(key, group, allProxies, allProxies, "profile-new")
	if len(ordered) != 4 ||
		ordered[0].ProxyId != "proxy-b" || ordered[1].ProxyId != "proxy-d" ||
		ordered[2].ProxyId != "proxy-a" || ordered[3].ProxyId != "proxy-c" {
		t.Fatalf("ordered = %#v, want [proxy-b proxy-d proxy-a proxy-c]", ordered)
	}
}

// 粘性（sticky）：偏好节点被占用时，优先选空闲成员；偏好节点空闲时仍保持偏好。
func TestOrderVirtualProxyCandidatesPrefersUnusedSticky(t *testing.T) {
	app := NewApp("")
	group := browser.ProxyVirtualGroup{
		GroupId:          "vg-unused-sticky",
		GroupName:        "unused-sticky",
		Strategy:         browser.ProxyVirtualGroupStrategySticky,
		PreferredProxyId: "proxy-b",
		SelectedProxyId:  "proxy-b",
		MemberProxyIds:   []string{"proxy-a", "proxy-b", "proxy-c"},
	}
	allProxies := []BrowserProxy{{ProxyId: "proxy-a"}, {ProxyId: "proxy-b"}, {ProxyId: "proxy-c"}}
	key := proxyVirtualGroupCursorKey(group.GroupId, group.GroupName)

	// 偏好节点空闲：仍选 proxy-b。
	ordered, _ := app.orderVirtualProxyCandidates(key, group, allProxies, allProxies, "profile-new")
	if ordered[0].ProxyId != "proxy-b" {
		t.Fatalf("空闲时 sticky 首选 = %q, want proxy-b", ordered[0].ProxyId)
	}

	// 偏好节点被其他实例占用：优先选空闲成员，且 proxy-b 排在已占用成员中。
	app.bindProfileProxyBridge("other-1", newProfileProxyBridgeRef("xray", "key-b", "proxy-b", config.BrowserConnectorXray))
	ordered, _ = app.orderVirtualProxyCandidates(key, group, allProxies, allProxies, "profile-new")
	// sticky 从偏好节点 proxy-b 起轮转，原顺序为 [proxy-b proxy-c proxy-a]；
	// 空闲的 proxy-c、proxy-a 整体前移，proxy-b 落到已占用组。
	if ordered[0].ProxyId != "proxy-c" || ordered[1].ProxyId != "proxy-a" || ordered[2].ProxyId != "proxy-b" {
		t.Fatalf("偏好节点被占用时 ordered = %#v, want [proxy-c proxy-a proxy-b]", ordered)
	}

	// 选点实例自身的旧绑定不计入占用（重启/故障切换场景）。
	app.bindProfileProxyBridge("profile-new", newProfileProxyBridgeRef("xray", "key-a", "proxy-a", config.BrowserConnectorXray))
	ordered, _ = app.orderVirtualProxyCandidates(key, group, allProxies, allProxies, "profile-new")
	// proxy-a 仅由自身占用，不计入；proxy-b 被 other-1 占用；proxy-c 空闲且应排第一。
	if ordered[0].ProxyId != "proxy-c" {
		t.Fatalf("排除自身绑定后首选 = %q, want proxy-c", ordered[0].ProxyId)
	}
}

// 全部成员都被其他实例占用时退回原策略顺序，不影响可用性。
func TestOrderVirtualProxyCandidatesAllUsedFallsBackToStrategy(t *testing.T) {
	app := NewApp("")
	group := browser.ProxyVirtualGroup{
		GroupId:        "vg-all-used",
		GroupName:      "all-used",
		Strategy:       browser.ProxyVirtualGroupStrategyRoundRobin,
		MemberProxyIds: []string{"proxy-a", "proxy-b"},
	}
	allProxies := []BrowserProxy{{ProxyId: "proxy-a"}, {ProxyId: "proxy-b"}}
	app.bindProfileProxyBridge("other-1", newProfileProxyBridgeRef("xray", "key-a", "proxy-a", config.BrowserConnectorXray))
	app.bindProfileProxyBridge("other-2", newProfileProxyBridgeRef("xray", "key-b", "proxy-b", config.BrowserConnectorXray))

	key := proxyVirtualGroupCursorKey(group.GroupId, group.GroupName)
	ordered, _ := app.orderVirtualProxyCandidates(key, group, allProxies, allProxies, "profile-new")
	if len(ordered) != 2 || ordered[0].ProxyId != "proxy-a" || ordered[1].ProxyId != "proxy-b" {
		t.Fatalf("全部占用时 ordered = %#v, want [proxy-a proxy-b]", ordered)
	}
}

// 异常故障切换：轮换目标优先选空闲成员，排除故障节点。
func TestPickVirtualGroupStartProxiesFailoverPrefersUnused(t *testing.T) {
	app := newVirtualGroupHealthTestApp(t)
	testedAt := time.Now().Format(time.RFC3339)
	group := browser.ProxyVirtualGroup{
		GroupId:        "vg-failover-unused",
		GroupName:      "failover-unused",
		Strategy:       browser.ProxyVirtualGroupStrategySticky,
		MemberProxyIds: []string{"proxy-a", "proxy-b", "proxy-c"},
	}
	proxies := []BrowserProxy{
		{ProxyId: "proxy-a", ProxyConfig: "http://a:8080", LastTestOk: true, LastTestedAt: testedAt, LastLatencyMs: 80, LastTestConnectorType: config.BrowserConnectorXray},
		{ProxyId: "proxy-b", ProxyConfig: "http://b:8080", LastTestOk: true, LastTestedAt: testedAt, LastLatencyMs: 90, LastTestConnectorType: config.BrowserConnectorXray},
		{ProxyId: "proxy-c", ProxyConfig: "http://c:8080", LastTestOk: true, LastTestedAt: testedAt, LastLatencyMs: 100, LastTestConnectorType: config.BrowserConnectorXray},
	}
	// proxy-b 是被占用且故障的当前节点，proxy-c 被另一个实例占用，proxy-a 空闲。
	app.bindProfileProxyBridge("profile-1", newProfileProxyBridgeRef("xray", "key-b", "proxy-b", config.BrowserConnectorXray))
	app.bindProfileProxyBridge("other-1", newProfileProxyBridgeRef("xray", "key-c", "proxy-c", config.BrowserConnectorXray))

	candidates := app.pickVirtualGroupStartProxies(group, proxies, "profile-1")
	next := firstVirtualGroupCandidateExcept(candidates.ordered, "proxy-b")
	if next == nil || next.ProxyId != "proxy-a" {
		t.Fatalf("故障切换目标 = %#v, want proxy-a（空闲成员优先）", next)
	}
}
