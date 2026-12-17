package backend

import (
	"ant-chrome/backend/internal/config"
	"ant-chrome/backend/internal/proxy"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func (a *App) unifiedProxyCoreHTTPClient(timeout time.Duration, proxyConfig string) (*http.Client, string, error) {
	return a.unifiedProxyCoreHTTPClientForProxyID(timeout, proxyConfig, "")
}

type proxyCoreClientTarget struct {
	proxyConfig   string
	proxyID       string
	proxies       []config.BrowserProxy
	connectorType string
	direct        bool
}

func (a *App) resolveProxyCoreClientTarget(proxyConfig string, proxyID string) (proxyCoreClientTarget, error) {
	if a == nil {
		return proxyCoreClientTarget{}, fmt.Errorf("\u5e94\u7528\u5b9e\u4f8b\u4e3a\u7a7a")
	}
	rawProxyConfig := strings.TrimSpace(proxyConfig)
	rawProxyID := strings.TrimSpace(proxyID)
	if rawProxyConfig == "__direct__" || strings.EqualFold(rawProxyConfig, "direct://") || (rawProxyConfig == "" && rawProxyID == "") {
		return proxyCoreClientTarget{direct: true}, nil
	}

	connectorType := config.BrowserConnectorXray
	var proxies []config.BrowserProxy
	if a.config != nil {
		connectorType = config.NormalizeBrowserConnectorType(a.config.Browser.DefaultConnectorType)
		if a.browserMgr != nil {
			proxies = a.getLatestProxies()
		} else {
			proxies = a.config.Browser.Proxies
		}
	}
	if rawProxyID != "" {
		found := false
		for _, item := range proxies {
			if strings.EqualFold(item.ProxyId, rawProxyID) {
				found = true
				break
			}
		}
		if !found {
			return proxyCoreClientTarget{}, fmt.Errorf("代理节点不存在: %s", rawProxyID)
		}
	}
	if parsed, err := url.Parse(rawProxyConfig); err == nil && isBadLocalHTTPSProxy(parsed) {
		return proxyCoreClientTarget{}, fmt.Errorf("\u4e0b\u8f7d\u4ee3\u7406\u4e0d\u80fd\u586b %s\uff0c127.0.0.1:443 \u901a\u5e38\u4e0d\u662f\u672c\u673a\u4ee3\u7406\u7aef\u53e3\uff1b\u8bf7\u6539\u6210\u771f\u5b9e\u4ee3\u7406\u7aef\u53e3\uff0c\u5982 socks5://127.0.0.1:7890\uff0c\u6216\u7559\u7a7a\u76f4\u8fde", parsed.Host)
	}
	return proxyCoreClientTarget{
		proxyConfig:   rawProxyConfig,
		proxyID:       rawProxyID,
		proxies:       proxies,
		connectorType: connectorType,
	}, nil
}

func (a *App) unifiedProxyCoreHTTPClientForProxyID(timeout time.Duration, proxyConfig string, proxyID string) (*http.Client, string, error) {
	target, err := a.resolveProxyCoreClientTarget(proxyConfig, proxyID)
	if err != nil {
		return nil, "", err
	}
	if target.direct {
		return &http.Client{Timeout: timeout, Transport: proxyCoreDirectTransport()}, "\u76f4\u8fde", nil
	}
	client, err := proxy.BuildProxyHTTPClient(target.proxyConfig, target.proxyID, target.proxies, a.xrayMgr, a.singboxMgr, a.clashMgr, a.mieruMgr, target.connectorType, timeout)
	if err != nil {
		return nil, "", err
	}
	return client, "\u7edf\u4e00\u4ee3\u7406\u8fde\u63a5\u94fe\u8def", nil
}

// pinnedProxyCoreHTTPClientForProxyID 给下载等长生命周期请求使用。
// release 必须在请求结束后调用，否则桥接引用不会释放。
func (a *App) pinnedProxyCoreHTTPClientForProxyID(timeout time.Duration, proxyConfig string, proxyID string) (*http.Client, func(), string, error) {
	target, err := a.resolveProxyCoreClientTarget(proxyConfig, proxyID)
	if err != nil {
		return nil, nil, "", err
	}
	if target.direct {
		client := &http.Client{Timeout: timeout, Transport: proxyCoreDirectTransport()}
		return client, func() { client.CloseIdleConnections() }, "\u76f4\u8fde", nil
	}
	client, release, err := proxy.BuildPinnedProxyHTTPClient(
		context.Background(),
		target.proxyConfig,
		target.proxyID,
		target.proxies,
		a.xrayMgr,
		a.singboxMgr,
		a.clashMgr,
		a.mieruMgr,
		target.connectorType,
		timeout,
	)
	if err != nil {
		return nil, nil, "", err
	}
	return client, release, "\u7edf\u4e00\u4ee3\u7406\u8fde\u63a5\u94fe\u8def", nil
}
