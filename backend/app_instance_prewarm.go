package backend

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"ant-chrome/backend/internal/logger"
	xproxy "golang.org/x/net/proxy"
)

var errEffectiveProxyUnsupported = errors.New("不支持的代理地址格式")

// prewarmEffectiveProxy 在实例启动成功后，经浏览器实际使用的代理地址发一次极小 HEAD 请求，
// 提前打通住宅代理出口隧道，降低用户首次访问延迟。
// 仅在实例所属分组显式开启「预热代理隧道」时调用，会消耗少量代理流量；默认关闭。
// 异步执行、不阻塞启动，失败只记日志不影响实例运行。
func (a *App) prewarmEffectiveProxy(effectiveProxy string, profileID string, groupName string, virtualGroupID string) {
	if a == nil || !a.shouldPrewarmGroup(groupName, virtualGroupID) {
		return
	}
	proxyAddr := strings.TrimSpace(effectiveProxy)
	if proxyAddr == "" || strings.EqualFold(proxyAddr, "direct://") || proxyAddr == "no_proxy://" {
		return
	}
	client, err := buildEffectiveProxyHTTPClient(proxyAddr, 8*time.Second)
	if err != nil {
		logger.New("Browser").Warn("启动前代理预热客户端构建失败",
			logger.F("profile_id", profileID),
			logger.F("error", err.Error()),
		)
		return
	}
	defer client.CloseIdleConnections()

	// 只发一次极小 HEAD，目标用项目已有的测速 URL；不下载正文。
	var targetURL string
	for _, candidate := range a.proxySpeedTestConfig().URLs {
		lower := strings.ToLower(strings.TrimSpace(candidate))
		if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
			targetURL = candidate
			break
		}
	}
	if targetURL == "" {
		targetURL = "http://www.gstatic.com/generate_204"
	}
	req, err := http.NewRequest(http.MethodHead, targetURL, nil)
	if err != nil {
		return
	}
	resp, err := client.Do(req)
	if err != nil {
		logger.New("Browser").Warn("启动前代理预热预连接失败",
			logger.F("profile_id", profileID),
			logger.F("error", err.Error()),
		)
		return
	}
	resp.Body.Close()
	logger.New("Browser").Debug("启动前代理预热完成", logger.F("profile_id", profileID))
}

// buildEffectiveProxyHTTPClient 按浏览器 --proxy-server 使用的地址格式构建 HTTP 客户端。
func buildEffectiveProxyHTTPClient(proxyAddr string, timeout time.Duration) (*http.Client, error) {
	lower := strings.ToLower(proxyAddr)
	switch {
	case strings.HasPrefix(lower, "socks5://"), strings.HasPrefix(lower, "socks5h://"):
		u, err := url.Parse(proxyAddr)
		if err != nil {
			return nil, err
		}
		var auth *xproxy.Auth
		if u.User != nil {
			pass, _ := u.User.Password()
			auth = &xproxy.Auth{User: u.User.Username(), Password: pass}
		}
		dialer, err := xproxy.SOCKS5("tcp", u.Host, auth, xproxy.Direct)
		if err != nil {
			return nil, err
		}
		ctxDialer, ok := dialer.(xproxy.ContextDialer)
		if !ok {
			return nil, errEffectiveProxyUnsupported
		}
		return &http.Client{Transport: &http.Transport{DialContext: ctxDialer.DialContext}, Timeout: timeout}, nil
	case strings.HasPrefix(lower, "http://"), strings.HasPrefix(lower, "https://"):
		u, err := url.Parse(proxyAddr)
		if err != nil {
			return nil, err
		}
		return &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(u)}, Timeout: timeout}, nil
	default:
		return nil, errEffectiveProxyUnsupported
	}
}
