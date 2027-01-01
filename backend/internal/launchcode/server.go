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
	"ant-chrome/backend/internal/config"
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
	port        int
	listenHost  string
	server      *http.Server
	listener    net.Listener
	mu          sync.Mutex
	authMu      sync.RWMutex
	logMu       sync.Mutex
	callLogs    []LaunchCallRecord
	taskMu      sync.Mutex
	activeTasks map[string]*launchTaskState
	nextTaskID  uint64
	cdpProfiles cdpProfileRoutes
	activeMu    sync.RWMutex
	activePort  int
	activeID    string
	activeName  string
	apiAuth     APIAuthConfig
}

// NewLaunchServer 创建 LaunchServer（默认仅监听本机 127.0.0.1）。
func NewLaunchServer(service *LaunchCodeService, starter BrowserStarter, mgr *browser.Manager, port int) *LaunchServer {
	return NewLaunchServerWithHost(service, starter, mgr, port, "")
}

// NewLaunchServerWithHost 创建 LaunchServer 并指定监听地址（127.0.0.1 / 0.0.0.0 / 指定 IP）。
func NewLaunchServerWithHost(service *LaunchCodeService, starter BrowserStarter, mgr *browser.Manager, port int, listenHost string) *LaunchServer {
	srv := &LaunchServer{
		service:     service,
		starter:     starter,
		browserMgr:  mgr,
		port:        port,
		listenHost:  config.LaunchServerListenHost(listenHost),
		activeTasks: make(map[string]*launchTaskState),
	}
	srv.SetAPIAuthConfig(APIAuthConfig{})
	return srv
}

// Start 非阻塞启动 HTTP 服务。
// 规则：
//   - port <= 0：自动分配随机可用端口（仅内部测试/显式传 0 时）
//   - port > 0：绑定指定固定端口；若被占用则直接返回错误
func (s *LaunchServer) Start() error {
	handler := s.buildHandler(true)

	preferredPort := s.port
	ln, port, err := bindLaunchListener(s.ListenHost(), preferredPort)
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
	log.Info("LaunchServer 已启动", logger.F("port", port))

	go func() {
		if serveErr := server.Serve(ln); serveErr != nil && serveErr != http.ErrServerClosed {
			log.Error("LaunchServer 异常退出", logger.F("error", serveErr.Error()))
		}
	}()

	return nil
}

func bindLaunchListener(listenHost string, preferredPort int) (net.Listener, int, error) {
	host := config.LaunchServerListenHost(listenHost)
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

// ListenHost 返回配置的监听地址（默认 127.0.0.1）。
func (s *LaunchServer) ListenHost() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return config.LaunchServerListenHost(s.listenHost)
}

// isLoopbackListen 是否只监听本机回环地址。
func (s *LaunchServer) isLoopbackListen() bool {
	ip := net.ParseIP(s.ListenHost())
	return ip != nil && ip.IsLoopback()
}

// advertiseHost 返回客户端实际可访问的主机地址：
// 仅本机 → 127.0.0.1；指定局域网 IP → 该 IP；0.0.0.0/:: → 自动选一个出口 IPv4。
func (s *LaunchServer) advertiseHost() string {
	return launchAdvertiseHost(s.ListenHost())
}

func launchAdvertiseHost(listenHost string) string {
	host := config.LaunchServerListenHost(listenHost)
	ip := net.ParseIP(host)
	if ip == nil {
		return config.DefaultLaunchServerListenHost
	}
	if ip.IsLoopback() {
		return config.DefaultLaunchServerListenHost
	}
	if ip.IsUnspecified() {
		if lanIP := detectOutboundIPv4(); lanIP != "" {
			return lanIP
		}
		return config.DefaultLaunchServerListenHost
	}
	return host
}

func detectOutboundIPv4() string {
	// 优先按默认路由探测本机出口 IPv4，避免多网卡时先命中的是虚拟网卡（WSL/VMware/VPN）。
	for _, target := range []string{"223.5.5.5:80", "8.8.8.8:80"} {
		conn, err := net.DialTimeout("udp4", target, 300*time.Millisecond)
		if err != nil {
			continue
		}
		addr, ok := conn.LocalAddr().(*net.UDPAddr)
		_ = conn.Close()
		if ok && addr != nil && addr.IP != nil {
			if v4 := addr.IP.To4(); v4 != nil && !v4.IsLoopback() && !v4.IsUnspecified() && !v4.IsLinkLocalUnicast() {
				return v4.String()
			}
		}
	}
	interfaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			var ip net.IP
			switch value := addr.(type) {
			case *net.IPNet:
				ip = value.IP
			case *net.IPAddr:
				ip = value.IP
			}
			if ip == nil || ip.IsLoopback() || ip.IsUnspecified() {
				continue
			}
			if v4 := ip.To4(); v4 != nil && !v4.IsLinkLocalUnicast() {
				return v4.String()
			}
		}
	}
	return ""
}

// advertisedHostForRequest 计算本次响应里应返回的可访问主机地址。
// 监听 0.0.0.0/:: 时优先使用客户端访问本服务所用的 Host，避免多网卡时返回错误网卡地址。
func (s *LaunchServer) advertisedHostForRequest(r *http.Request) string {
	host := s.ListenHost()
	ip := net.ParseIP(host)
	if ip != nil && ip.IsUnspecified() && r != nil {
		requestHost := strings.TrimSpace(r.Host)
		if parsedHost, _, err := net.SplitHostPort(requestHost); err == nil {
			requestHost = parsedHost
		}
		requestHost = strings.Trim(requestHost, "[]")
		if requestHost != "" {
			if requestIP := net.ParseIP(requestHost); requestIP == nil || (!requestIP.IsUnspecified() && !requestIP.IsLoopback()) {
				return requestHost
			}
		}
	}
	return s.advertiseHost()
}

func (s *LaunchServer) urlForHost(port int, host string) string {
	if port <= 0 {
		return ""
	}
	if host == "" {
		host = s.advertiseHost()
	}
	return "http://" + net.JoinHostPort(host, strconv.Itoa(port))
}

func (s *LaunchServer) urlForPort(port int) string {
	return s.urlForHost(port, s.advertiseHost())
}

// BaseURL 返回对外暴露的 API 基础地址（含监听地址与实际端口）。
func (s *LaunchServer) BaseURL() string {
	return s.urlForPort(s.Port())
}

// CDPURL 返回对外暴露的固定 CDP 入口地址。
func (s *LaunchServer) CDPURL() string {
	return s.urlForPort(s.Port())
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
	// /cdp/<实例> 拉起实例时，App 层的启动流程也会调到这里；按实例挡掉，不改 "/" 的绑定。
	if s.cdpProfiles.activationHeld(profile.ProfileId) {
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
