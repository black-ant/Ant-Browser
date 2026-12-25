package backend

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"ant-chrome/backend/internal/logger"
)

const (
	silentWindowExtInternalDir = "_internal"
	silentWindowExtDirName     = "_ant_silent_window_ext"

	silentWorkerWaitTimeout   = 10 * time.Second
	silentEvaluateTimeout     = 20 * time.Second
	silentPageTargetTimeout   = 5 * time.Second
	silentPollInterval        = 150 * time.Millisecond
	silentCreateWindowExprFmt = `new Promise((resolve, reject) => {
  chrome.windows.create({ url: %s, state: "minimized", focused: false }, (win) => {
    const err = chrome.runtime.lastError;
    if (err) return reject(new Error(err.message || String(err)));
    resolve({ windowId: win && win.id || 0 });
  });
})`
)

const silentWindowExtManifest = `{
  "manifest_version": 3,
  "name": "Ant Silent Window Helper",
  "version": "1.0.0",
  "permissions": ["windows"],
  "background": { "service_worker": "sw.js" }
}
`

// silentWindowExtDir 返回内部助手扩展的固定目录，位于应用数据目录 data/_internal/_ant_silent_window_ext。
func (a *App) silentWindowExtDir() string {
	return filepath.Join(a.appDataDir(), silentWindowExtInternalDir, silentWindowExtDirName)
}

// ensureSilentWindowExtension 在运行时写入内部助手扩展（MV3，声明 windows 权限）。
// 内容固定，已存在且一致时直接复用。
func (a *App) ensureSilentWindowExtension() (string, error) {
	dir := a.silentWindowExtDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("创建静默启动助手扩展目录失败: %w", err)
	}
	manifestPath := filepath.Join(dir, "manifest.json")
	if current, err := os.ReadFile(manifestPath); err != nil || string(current) != silentWindowExtManifest {
		if err := os.WriteFile(manifestPath, []byte(silentWindowExtManifest), 0o644); err != nil {
			return "", fmt.Errorf("写入静默启动助手扩展 manifest 失败: %w", err)
		}
	}
	swPath := filepath.Join(dir, "sw.js")
	if _, err := os.Stat(swPath); os.IsNotExist(err) {
		if err := os.WriteFile(swPath, []byte(""), 0o644); err != nil {
			return "", fmt.Errorf("写入静默启动助手扩展 service worker 失败: %w", err)
		}
	} else if err != nil {
		return "", fmt.Errorf("读取静默启动助手扩展 service worker 失败: %w", err)
	}
	return dir, nil
}

// ensureSilentWindowExtensionLoaded 通过 CDP Extensions.getExtensions 检查助手扩展是否已加载，
// 未加载则调用 Extensions.loadUnpacked 加载，并返回其扩展 ID。
func ensureSilentWindowExtensionLoaded(debugPort int, extDir string) (string, error) {
	loaded, err := cdpBrowserCallResult(debugPort, cdpMethodExtensionsGet, nil)
	if err != nil {
		return "", fmt.Errorf("CDP 扩展接口不可用，无法静默启动: %w", classifySilentExtensionError(err))
	}
	extID := findSilentHelperExtensionID(loaded, extDir)
	if extID != "" {
		return extID, nil
	}
	result, err := cdpBrowserCallResult(debugPort, cdpMethodExtensionsLoad, map[string]any{"path": extDir})
	if err != nil {
		// 路径分隔符差异可能让 getExtensions 未命中但扩展实际已加载，按扩展名重试匹配。
		if retry, getErr := cdpBrowserCallResult(debugPort, cdpMethodExtensionsGet, nil); getErr == nil {
			if id := findSilentHelperExtensionID(retry, extDir); id != "" {
				return id, nil
			}
		}
		return "", fmt.Errorf("通过 CDP 加载静默启动助手扩展失败: %w", classifySilentExtensionError(err))
	}
	extID = strings.TrimSpace(fmt.Sprint(result["id"]))
	if extID == "" || extID == "<nil>" {
		return "", fmt.Errorf("通过 CDP 加载静默启动助手扩展未返回扩展 ID")
	}
	return extID, nil
}

// findSilentHelperExtensionID 从 Extensions.getExtensions 结果中定位内部助手扩展。
// 先按路径匹配（忽略分隔符差异），再按扩展名匹配，避免误命中其他已加载插件。
func findSilentHelperExtensionID(loaded map[string]any, extDir string) string {
	items, ok := loaded["extensions"].([]any)
	if !ok {
		return ""
	}
	wantPath := strings.ToLower(strings.ReplaceAll(normalizeExtensionPath(extDir), "\\", "/"))
	for _, item := range items {
		entry, ok := item.(map[string]any)
		if !ok {
			continue
		}
		path, _ := entry["path"].(string)
		cleanPath := strings.ToLower(strings.ReplaceAll(normalizeExtensionPath(path), "\\", "/"))
		name, _ := entry["name"].(string)
		if (wantPath != "" && cleanPath == wantPath) || name == "Ant Silent Window Helper" {
			if id, _ := entry["id"].(string); strings.TrimSpace(id) != "" {
				return strings.TrimSpace(id)
			}
		}
	}
	return ""
}

type cdpListTarget struct {
	ID                   string `json:"id"`
	Type                 string `json:"type"`
	URL                  string `json:"url"`
	WebSocketDebuggerUrl string `json:"webSocketDebuggerUrl"`
}

func listCDPJSONTargets(debugPort int) ([]cdpListTarget, error) {
	body, err := cdpGetEndpointBody(debugPort, "/json/list")
	if err != nil {
		return nil, err
	}
	var targets []cdpListTarget
	if err := json.Unmarshal(body, &targets); err != nil {
		return nil, fmt.Errorf("解析 /json/list 失败: %w", err)
	}
	return targets, nil
}

func waitSilentExtensionWorker(debugPort int, extID string, timeout time.Duration) (string, error) {
	prefix := "chrome-extension://" + strings.ToLower(strings.TrimSpace(extID)) + "/"
	deadline := time.Now().Add(timeout)
	for {
		targets, err := listCDPJSONTargets(debugPort)
		if err == nil {
			for _, target := range targets {
				if target.Type == "service_worker" && strings.HasPrefix(strings.ToLower(target.URL), prefix) && target.WebSocketDebuggerUrl != "" {
					return target.WebSocketDebuggerUrl, nil
				}
			}
		}
		if time.Now().After(deadline) {
			return "", fmt.Errorf("等待静默启动助手扩展 service_worker 超时（%s，扩展 ID=%s）", timeout, extID)
		}
		time.Sleep(silentPollInterval)
	}
}

func cdpEvaluateOnTarget(wsURL string, expression string, timeout time.Duration) (map[string]any, error) {
	conn, err := cdpDialWebSocket(wsURL)
	if err != nil {
		return nil, fmt.Errorf("连接助手扩展 service_worker WebSocket 失败: %w", err)
	}
	defer conn.Close()
	conn.SetReadDeadline(time.Now().Add(timeout))

	msg := cdpMessage{Id: 1, Method: "Runtime.evaluate", Params: map[string]any{
		"expression":    expression,
		"awaitPromise":  true,
		"returnByValue": true,
	}}
	if err := conn.WriteJSON(msg); err != nil {
		return nil, fmt.Errorf("发送 Runtime.evaluate 失败: %w", err)
	}
	for {
		var resp cdpResponse
		if err := conn.ReadJSON(&resp); err != nil {
			return nil, fmt.Errorf("读取 Runtime.evaluate 响应失败: %w", err)
		}
		if resp.Id != msg.Id {
			continue
		}
		if resp.Error != nil {
			return nil, fmt.Errorf("Runtime.evaluate 返回错误: %s", resp.Error.Message)
		}
		if resp.Result == nil {
			return nil, fmt.Errorf("Runtime.evaluate 返回空结果")
		}
		if exc, ok := resp.Result["exceptionDetails"]; ok && exc != nil {
			return nil, fmt.Errorf("静默创建最小化窗口失败: %v", exc)
		}
		return resp.Result, nil
	}
}

func waitSilentPageTarget(debugPort int, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		targets, err := listCDPJSONTargets(debugPort)
		if err == nil {
			for _, target := range targets {
				if target.Type == "page" {
					return nil
				}
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("等待静默最小化窗口的 page 目标超时（%s）", timeout)
		}
		time.Sleep(silentPollInterval)
	}
}

// openSilentStartWindow 原子地创建已最小化的窗口，并在同一最小化窗口内后台打开其余启动地址。
// 任一步失败都返回明确错误，由调用方停止本次启动进程，避免留下无窗口进程。
func (a *App) openSilentStartWindow(debugPort int, targets []string) error {
	log := logger.New("Browser")
	normalized := normalizeNonEmptyStrings(targets)
	if len(normalized) == 0 {
		normalized = []string{"about:blank"}
	}

	extDir, err := a.ensureSilentWindowExtension()
	if err != nil {
		return err
	}
	extID, err := ensureSilentWindowExtensionLoaded(debugPort, extDir)
	if err != nil {
		return err
	}
	workerWS, err := waitSilentExtensionWorker(debugPort, extID, silentWorkerWaitTimeout)
	if err != nil {
		return err
	}

	firstURLJSON, err := json.Marshal(normalized[0])
	if err != nil {
		return fmt.Errorf("序列化首个启动地址失败: %w", err)
	}
	expression := fmt.Sprintf(silentCreateWindowExprFmt, string(firstURLJSON))
	result, err := cdpEvaluateOnTarget(workerWS, expression, silentEvaluateTimeout)
	if err != nil {
		return err
	}
	if remoteObj, ok := result["result"].(map[string]any); ok {
		if exception, ok := remoteObj["description"].(string); ok && exception != "" {
			return fmt.Errorf("静默创建最小化窗口失败: %s", exception)
		}
	}

	if err := waitSilentPageTarget(debugPort, silentPageTargetTimeout); err != nil {
		return err
	}

	for _, url := range normalized[1:] {
		if _, err := cdpBrowserCallResult(debugPort, "Target.createTarget", map[string]any{
			"url":        url,
			"background": true,
		}); err != nil {
			return fmt.Errorf("后台打开启动页 %s 失败: %w", url, err)
		}
	}

	log.Info("静默启动窗口已最小化创建",
		logger.F("debug_port", debugPort),
		logger.F("target_count", len(normalized)),
		logger.F("extension_id", extID),
	)
	return nil
}
