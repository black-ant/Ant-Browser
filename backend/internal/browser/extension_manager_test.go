package browser

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ant-chrome/backend/internal/config"
)

func TestNormalizeChromeDownloadVersion(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"144.0.7559.132", "144.0.7559.132"},
		{"Chrome/150.0.0.0 Safari/537.36", "150.0.0.0"},
		{"134", "134.0.0.0"},
		{"  ", fallbackChromeDownloadVersion},
		{"not-a-version", fallbackChromeDownloadVersion},
	}
	for _, tc := range cases {
		if got := normalizeChromeDownloadVersion(tc.in); got != tc.want {
			t.Errorf("normalizeChromeDownloadVersion(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestBuildChromeExtensionDownloadURLWithVersion(t *testing.T) {
	url := BuildChromeExtensionDownloadURLWithVersion("ndcilemeklimfdndjfpjcnmlknkmnife", "144.0.7559.132")
	if !strings.Contains(url, "prodversion=144.0.7559.132") {
		t.Fatalf("下载链接未使用内核版本，实际: %s", url)
	}
	if strings.Contains(url, "prodversion=120.0.0.0") {
		t.Fatalf("下载链接仍写死 120: %s", url)
	}
}

func TestResolveDownloadChromeVersionUsesLocalCore(t *testing.T) {
	appRoot := t.TempDir()
	coreDir := filepath.Join(appRoot, "chrome-144")
	if err := os.MkdirAll(coreDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(coreDir, "manifest.json"), []byte(`{"version":"144.0.7559.132"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	mgr := &Manager{
		AppRoot: appRoot,
		Config: &config.Config{},
	}
	mgr.Config.Browser.Cores = []Core{
		{CoreId: "core-144", CorePath: coreDir, IsDefault: true},
	}
	if got := mgr.resolveDownloadChromeVersion(); got != "144.0.7559.132" {
		t.Fatalf("应使用本地内核版本 144.0.7559.132，实际: %s", got)
	}
}

func TestResolveDownloadChromeVersionFallback(t *testing.T) {
	mgr := &Manager{AppRoot: t.TempDir(), Config: &config.Config{}}
	if got := mgr.resolveDownloadChromeVersion(); got != fallbackChromeDownloadVersion {
		t.Fatalf("无内核时应回退 %s，实际: %s", fallbackChromeDownloadVersion, got)
	}
}

func TestDownloadChromeExtensionCRXOnceNoContent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	_, err := downloadChromeExtensionCRXOnce(context.Background(), srv.Client(), srv.URL, "144.0.0.0")
	if err == nil {
		t.Fatal("HTTP 204 应返回明确错误")
	}
	if !strings.Contains(err.Error(), "204") {
		t.Fatalf("错误应说明 204: %v", err)
	}
	if isRetryableExtensionDownloadError(err) {
		t.Fatal("204 不应重试")
	}
}

func TestDownloadChromeExtensionCRXOnceEmptyBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	_, err := downloadChromeExtensionCRXOnce(context.Background(), srv.Client(), srv.URL, "144.0.0.0")
	if err == nil {
		t.Fatal("空响应体应返回明确错误")
	}
	if !strings.Contains(err.Error(), "为空") {
		t.Fatalf("错误应说明插件包为空: %v", err)
	}
	if isRetryableExtensionDownloadError(err) {
		t.Fatal("空包不应重试")
	}
}

func TestDownloadChromeExtensionCRXOnceUserAgentUsesVersion(t *testing.T) {
	receivedUA := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedUA = r.Header.Get("User-Agent")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("PK\x03\x04fake-crx"))
	}))
	defer srv.Close()

	data, err := downloadChromeExtensionCRXOnce(context.Background(), srv.Client(), srv.URL, "144.0.0.0")
	if err != nil {
		t.Fatalf("正常下载不应报错: %v", err)
	}
	if string(data) != "PK\x03\x04fake-crx" {
		t.Fatalf("下载数据不匹配: %s", string(data))
	}
	if !strings.Contains(receivedUA, "Chrome/144.0.0.0") {
		t.Fatalf("User-Agent 应使用内核版本，实际: %s", receivedUA)
	}
}
