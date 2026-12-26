package launchcode

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"ant-chrome/backend/internal/automation"
	"ant-chrome/backend/internal/browser"
	"ant-chrome/backend/internal/logger"
)

// BrowserStarter 浏览器启动接口（由 App 层实现并注入）
type BrowserStarter interface {
	StartInstance(profileId string) (*browser.Profile, error)
}

// BrowserStatusProvider 可选接口：提供实例运行态查询。
type BrowserStatusProvider interface {
	StatusInstance(profileId string) (*browser.Profile, error)
}

// LaunchRequestParams 支持外部自动化透传的一次性启动参数
type LaunchRequestParams struct {
	LaunchArgs           []string `json:"launchArgs"`
	StartURLs            []string `json:"startUrls"`
	SkipDefaultStartURLs bool     `json:"skipDefaultStartUrls"`
	ProxyId              string   `json:"proxyId"`
	ProxyConfig          string   `json:"proxyConfig"`
	Background           bool     `json:"background"`
}

// LaunchRequest POST /api/launch 的请求体
type LaunchRequest struct {
	Code        string          `json:"code"`
	Key         string          `json:"key"`
	ProfileID   string          `json:"profileId"`
	ProfileName string          `json:"profileName"`
	Keyword     string          `json:"keyword"`
	Keywords    []string        `json:"keywords"`
	Tag         string          `json:"tag"`
	Tags        []string        `json:"tags"`
	GroupID     string          `json:"groupId"`
	MatchMode   string          `json:"matchMode"`
	Selector    *LaunchSelector `json:"selector"`
	LaunchRequestParams
}

// BrowserStarterWithParams 可选接口：支持带参数启动实例
type BrowserStarterWithParams interface {
	StartInstanceWithParams(profileId string, params LaunchRequestParams) (*browser.Profile, error)
}

// BrowserStopper 可选接口：支持停止运行中的实例。
type BrowserStopper interface {
	StopInstance(profileId string) (*browser.Profile, error)
}

// BrowserDebugWaiter 可选接口：等待实例调试端口进入可接管状态。
type BrowserDebugWaiter interface {
	WaitInstanceDebugReady(profileId string, debugPort int, timeout time.Duration) (*browser.Profile, bool, error)
}

// AutomationScriptLister 可选接口：提供自动化脚本列表。
type AutomationScriptLister interface {
	AutomationScriptList() ([]automation.ScriptRecord, error)
}

// AutomationScriptGetter 可选接口：提供单个自动化脚本详情。
type AutomationScriptGetter interface {
	AutomationScriptGet(scriptID string) (*automation.ScriptRecord, error)
}

// AutomationScriptRunner 可选接口：执行自动化脚本。
type AutomationScriptRunner interface {
	AutomationScriptRunWithOptions(input automation.ScriptRunRequest) (*automation.ScriptRunRecord, error)
}

// AutomationScriptRunLister 可选接口：提供自动化脚本运行记录。
type AutomationScriptRunLister interface {
	AutomationScriptRunList(limit int) ([]automation.ScriptRunRecord, error)
}

// LaunchCallRecord 接口调用记录
type LaunchCallRecord struct {
	Timestamp   string              `json:"timestamp"`
	Method      string              `json:"method"`
	Path        string              `json:"path"`
	ClientIP    string              `json:"clientIp"`
	Code        string              `json:"code"`
	Selector    LaunchSelector      `json:"selector,omitempty"`
	ProfileID   string              `json:"profileId"`
	ProfileName string              `json:"profileName"`
	Params      LaunchRequestParams `json:"params"`
	OK          bool                `json:"ok"`
	Status      int                 `json:"status"`
	Error       string              `json:"error"`
	DurationMs  int64               `json:"durationMs"`
}

// LaunchServer 本地 HTTP 唤起服务
type LaunchServer struct {
	service     *LaunchCodeService
	starter     BrowserStarter
	browserMgr  *browser.Manager
	host        string
	port        int
	server      *http.Server
	listener    net.Listener
	mu          sync.Mutex
	authMu      sync.RWMutex
	logMu       sync.Mutex
	callLogs    []LaunchCallRecord
	taskMu      sync.Mutex
	activeTasks map[string]*launchTaskState
	nextTaskID  uint64
	activeMu    sync.RWMutex
	activePort  int
	activeID    string
	activeName  string
	apiAuth     APIAuthConfig
}

// NewLaunchServer 创建 LaunchServer。
// host 为空或 localhost 时归一为 127.0.0.1；传 0.0.0.0 会监听所有网卡。
func NewLaunchServer(service *LaunchCodeService, starter BrowserStarter, mgr *browser.Manager, host string, port int) *LaunchServer {
	srv := &LaunchServer{
		service:     service,
		starter:     starter,
		browserMgr:  mgr,
		host:        normalizeBindHost(host),
		port:        port,
		activeTasks: make(map[string]*launchTaskState),
	}
	srv.SetAPIAuthConfig(APIAuthConfig{})
	return srv
}

// normalizeBindHost 把空值/本机别名归一为 127.0.0.1。
func normalizeBindHost(host string) string {
	host = strings.TrimSpace(host)
	if host == "" || strings.EqualFold(host, "localhost") {
		return "127.0.0.1"
	}
	return host
}

// isLoopbackBindHost 判断监听地址是否只绑定本机。
func isLoopbackBindHost(host string) bool {
	host = strings.TrimSpace(host)
	if host == "" || strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// advertiseHost 返回写进 URL 的对外地址：监听通配地址时取首个非回环 IPv4。
func advertiseHost(host string) string {
	host = strings.TrimSpace(host)
	if host == "" || isLoopbackBindHost(host) {
		return "127.0.0.1"
	}
	if host != "0.0.0.0" && host != "::" {
		return host
	}
	if ip := preferredLANIPv4(); ip != "" {
		return ip
	}
	return "127.0.0.1"
}

// virtualInterfacePrefixes 是常见的虚拟网卡前缀，避免把 Docker/隧道地址当成对外地址。
var virtualInterfacePrefixes = []string{
	"utun", "bridge", "docker", "vmenet", "awdl", "llw", "gif", "stf", "anpi", "vmnet",
}

// preferredLANIPv4 选取最可能的局域网 IPv4：跳过回环、down 与虚拟网卡，优先私有网段。
func preferredLANIPv4() string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	var fallback []string
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		name := strings.ToLower(iface.Name)
		isVirtual := false
		for _, prefix := range virtualInterfacePrefixes {
			if strings.HasPrefix(name, prefix) {
				isVirtual = true
				break
			}
		}
		if isVirtual {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}
			ip4 := ipNet.IP.To4()
			if ip4 == nil || strings.HasPrefix(ip4.String(), "169.254.") {
				continue
			}
			if isPrivateIPv4(ip4) {
				return ip4.String()
			}
			fallback = append(fallback, ip4.String())
		}
	}
	if len(fallback) > 0 {
		return fallback[0]
	}
	return ""
}

// isPrivateIPv4 判断是否为 RFC1918 私有地址。
func isPrivateIPv4(ip net.IP) bool {
	return ip[0] == 10 ||
		(ip[0] == 172 && ip[1] >= 16 && ip[1] <= 31) ||
		(ip[0] == 192 && ip[1] == 168)
}

// Start 非阻塞启动 HTTP 服务。
// 规则：
//   - port <= 0：自动分配随机可用端口（仅内部测试/显式传 0 时）
//   - port > 0：绑定指定固定端口；若被占用则直接返回错误
func (s *LaunchServer) Start() error {
	// 仅绑定本机时保留 localhost 来源检查；开放局域网后由 API Key 负责鉴权。
	handler := s.buildHandler(isLoopbackBindHost(s.host))

	preferredPort := s.port
	ln, port, err := bindLaunchListener(s.host, preferredPort)
	if err != nil {
		return err
	}

	// 在启动 goroutine 之前先固定本轮 server/listener 的引用：
	// Stop 会把 s.server 置空，若 goroutine 运行时再读字段就会拿到 nil。
	server := &http.Server{Handler: handler}
	s.mu.Lock()
	s.port = port
	s.server = server
	s.listener = ln
	s.mu.Unlock()

	log := logger.New("LaunchServer")
	if preferredPort <= 0 {
		log.Debug("LaunchServer 使用随机端口", logger.F("port", port))
	} else {
		log.Debug("LaunchServer 使用固定端口", logger.F("port", port))
	}
	auth := s.apiAuthConfig()
	if auth.Active() {
		log.Info("LaunchServer API 认证已启用", logger.F("header", auth.Header))
	} else if auth.Requested() && !auth.Configured() {
		log.Warn("LaunchServer API 认证配置未生效", logger.F("reason", "api_key is empty"), logger.F("header", auth.Header))
	}
	if !isLoopbackBindHost(s.host) && !auth.Active() {
		log.Warn("LaunchServer 已开放局域网但未启用 API Key", logger.F("host", s.host), logger.F("hint", "建议在 config.yaml 的 launch_server.auth 配置 api_key"))
	}
	log.Info("LaunchServer 已启动", logger.F("port", port))

	go func() {
		if serveErr := server.Serve(ln); serveErr != nil && serveErr != http.ErrServerClosed {
			log.Error("LaunchServer 异常退出", logger.F("error", serveErr.Error()))
		}
	}()

	return nil
}

func bindLaunchListener(host string, preferredPort int) (net.Listener, int, error) {
	host = normalizeBindHost(host)
	if preferredPort <= 0 {
		ln, err := net.Listen("tcp", net.JoinHostPort(host, "0"))
		if err != nil {
			return nil, 0, fmt.Errorf("自动分配端口失败: %w", err)
		}
		port, err := listenerPort(ln)
		if err != nil {
			_ = ln.Close()
			return nil, 0, err
		}
		return ln, port, nil
	}

	addr := net.JoinHostPort(host, strconv.Itoa(preferredPort))
	ln, err := net.Listen("tcp", addr)
	if err == nil {
		return ln, preferredPort, nil
	}
	return nil, 0, fmt.Errorf("端口 %d 不可用: %w", preferredPort, err)
}

func listenerPort(ln net.Listener) (int, error) {
	if ln == nil {
		return 0, fmt.Errorf("listener is nil")
	}
	if tcpAddr, ok := ln.Addr().(*net.TCPAddr); ok {
		return tcpAddr.Port, nil
	}

	_, rawPort, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		return 0, fmt.Errorf("解析监听地址失败: %w", err)
	}
	port, err := strconv.Atoi(rawPort)
	if err != nil {
		return 0, fmt.Errorf("解析端口失败: %w", err)
	}
	return port, nil
}

// Stop 优雅关闭（5 秒超时）
func (s *LaunchServer) Stop() error {
	s.mu.Lock()
	srv := s.server
	ln := s.listener
	s.server = nil
	s.listener = nil
	s.mu.Unlock()

	// 先让 http.Server 正常关闭（它自己会关掉已注册的监听器），
	// 再兜底关闭可能还没被 Serve 接管的本轮监听器。
	// 不能反过来先关：重复关闭会让 Shutdown 返回 "use of closed network connection"，
	// 调用方会误判“停止失败”，从而跳过恢复逻辑。
	var stopErr error
	if srv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		stopErr = srv.Shutdown(ctx)
		cancel()
		if errors.Is(stopErr, net.ErrClosed) {
			stopErr = nil
		}
	}
	if ln != nil {
		_ = ln.Close()
	}
	return stopErr
}

// Port 返回实际绑定的端口
func (s *LaunchServer) Port() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.port
}

// Host 返回当前监听地址。
func (s *LaunchServer) Host() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.host
}

// AdvertiseHost 返回写进 URL 的对外地址；监听通配地址时取首个非回环 IPv4。
func AdvertiseHost(host string) string {
	return advertiseHost(host)
}

// CDPURL 返回对外暴露的固定 CDP 入口地址。
func (s *LaunchServer) CDPURL() string {
	port := s.Port()
	if port <= 0 {
		return ""
	}
	return fmt.Sprintf("http://%s:%d", advertiseHost(s.Host()), port)
}

// ActiveDebugPort 返回当前活动实例的内部调试端口。
func (s *LaunchServer) ActiveDebugPort() int {
	s.activeMu.RLock()
	defer s.activeMu.RUnlock()
	return s.activePort
}

// SetActiveProfile 将统一入口切换到指定实例的调试端口。
func (s *LaunchServer) SetActiveProfile(profile *browser.Profile) {
	if profile == nil || profile.DebugPort <= 0 || !profile.DebugReady {
		return
	}

	s.activeMu.Lock()
	s.activePort = profile.DebugPort
	s.activeID = profile.ProfileId
	s.activeName = profile.ProfileName
	s.activeMu.Unlock()
}

// ClearActiveProfile 在当前活动实例停止后清空统一入口。
func (s *LaunchServer) ClearActiveProfile(profileID string) {
	profileID = strings.TrimSpace(profileID)
	if profileID == "" {
		return
	}

	s.activeMu.Lock()
	if s.activeID == profileID {
		s.activePort = 0
		s.activeID = ""
		s.activeName = ""
	}
	s.activeMu.Unlock()
}

func (s *LaunchServer) activeTarget() (int, string, string) {
	s.activeMu.RLock()
	defer s.activeMu.RUnlock()
	return s.activePort, s.activeID, s.activeName
}

// ActiveProfile 返回当前统一 CDP 入口对应的实例信息。
func (s *LaunchServer) ActiveProfile() (string, string, int) {
	port, profileID, profileName := s.activeTarget()
	return profileID, profileName, port
}
