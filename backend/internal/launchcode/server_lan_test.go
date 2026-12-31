package launchcode

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ant-chrome/backend/internal/config"
)

func TestLaunchAdvertiseHost(t *testing.T) {
	cases := []struct {
		listenHost string
		want       string
	}{
		{"127.0.0.1", "127.0.0.1"},
		{"", "127.0.0.1"},
		{"localhost", "127.0.0.1"},
		{"192.168.10.20", "192.168.10.20"},
	}
	for _, tc := range cases {
		if got := launchAdvertiseHost(tc.listenHost); got != tc.want {
			t.Fatalf("launchAdvertiseHost(%q) = %q, want %q", tc.listenHost, got, tc.want)
		}
	}
	// 0.0.0.0 不能直接作为对外地址，必须解析成具体可访问的 IP。
	got := launchAdvertiseHost("0.0.0.0")
	if got == "" || got == "0.0.0.0" {
		t.Fatalf("launchAdvertiseHost(0.0.0.0) = %q, must not be unspecified address", got)
	}
}

func TestNormalizeLaunchServerListenHost(t *testing.T) {
	if host, err := config.NormalizeLaunchServerListenHost(""); err != nil || host != "127.0.0.1" {
		t.Fatalf("empty host = %q, %v", host, err)
	}
	if host, err := config.NormalizeLaunchServerListenHost("0.0.0.0"); err != nil || host != "0.0.0.0" {
		t.Fatalf("0.0.0.0 = %q, %v", host, err)
	}
	if _, err := config.NormalizeLaunchServerListenHost("not-an-ip"); err == nil {
		t.Fatal("invalid listen host must be rejected")
	}
}

func TestLaunchServerLoopbackRejectsLanRemote(t *testing.T) {
	server := NewLaunchServer(nil, nil, nil, 0)
	handler := server.buildHandler(true)

	request := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/api/health", nil)
	request.RemoteAddr = "192.168.1.50:12345"
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("loopback listen should reject LAN remote, got %d", recorder.Code)
	}
}

func TestLaunchServerLanListenAllowsRemoteAndRespectsAuth(t *testing.T) {
	server := NewLaunchServerWithHost(nil, nil, nil, 0, "0.0.0.0")
	handler := server.buildHandler(true)

	// 默认未启用鉴权：局域网来源可访问
	request := httptest.NewRequest(http.MethodGet, "http://192.168.1.10/api/health", nil)
	request.RemoteAddr = "192.168.1.50:12345"
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("LAN listen should allow remote when auth is inactive, got %d", recorder.Code)
	}

	// 启用 API Key 后，未带 Key 的局域网请求（含 CDP 入口）返回 401
	server.SetAPIAuthConfig(APIAuthConfig{Enabled: true, APIKey: "secret-key"})
	for _, path := range []string{"/api/health", "/json/version"} {
		request := httptest.NewRequest(http.MethodGet, "http://192.168.1.10"+path, nil)
		request.RemoteAddr = "192.168.1.50:12345"
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusUnauthorized {
			t.Fatalf("path %s without key should be 401, got %d", path, recorder.Code)
		}
	}

	request = httptest.NewRequest(http.MethodGet, "http://192.168.1.10/api/health", nil)
	request.RemoteAddr = "192.168.1.50:12345"
	request.Header.Set(DefaultAPIKeyHeader, "secret-key")
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("request with valid key should be 200, got %d", recorder.Code)
	}
}

func TestLaunchServerLanBaseURLUsesReachableHost(t *testing.T) {
	server := NewLaunchServerWithHost(nil, nil, nil, 0, "0.0.0.0")
	if err := server.Start(); err != nil {
		t.Fatalf("Start returned error: %v", err)
	}
	defer server.Stop()
	baseURL := server.BaseURL()
	if !strings.HasPrefix(baseURL, "http://") || strings.Contains(baseURL, "0.0.0.0") {
		t.Fatalf("BaseURL = %q, want reachable http URL without 0.0.0.0", baseURL)
	}
	if server.CDPURL() != baseURL {
		t.Fatalf("CDPURL = %q, want %q", server.CDPURL(), baseURL)
	}

	// 监听 0.0.0.0 时，按请求 Host 返回客户端实际访问的地址（多网卡场景更可靠）。
	request := httptest.NewRequest(http.MethodGet, "http://192.168.50.10:19876/api/health", nil)
	request.Host = "192.168.50.10:19876"
	if got := server.advertisedHostForRequest(request); got != "192.168.50.10" {
		t.Fatalf("advertisedHostForRequest = %q, want 192.168.50.10", got)
	}
}
