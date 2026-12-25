package check

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

// errMethodMissing 表示内核明确回答没有这个 CDP 方法，与超时、断线等失败区分开。
var errMethodMissing = errors.New("内核没有这个 CDP 方法")

type target struct {
	Type  string `json:"type"`
	URL   string `json:"url"`
	WSURL string `json:"webSocketDebuggerUrl"`
}

type endpoint struct{ port int }

func (e endpoint) get(ctx context.Context, path string, out any) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d%s", e.port, path), nil)
	if err != nil {
		return err
	}
	response, err := http.DefaultTransport.RoundTrip(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%s 返回 HTTP %d", path, response.StatusCode)
	}
	return json.NewDecoder(response.Body).Decode(out)
}

func (e endpoint) browserWS(ctx context.Context) (wsURL, product string, err error) {
	var version struct {
		Browser string `json:"Browser"`
		WSURL   string `json:"webSocketDebuggerUrl"`
	}
	if err := e.get(ctx, "/json/version", &version); err != nil {
		return "", "", err
	}
	if version.WSURL == "" {
		return "", "", fmt.Errorf("/json/version 没有返回调试地址")
	}
	return version.WSURL, version.Browser, nil
}

func (e endpoint) targets(ctx context.Context) ([]target, error) {
	var list []target
	err := e.get(ctx, "/json/list", &list)
	return list, err
}

// waitTarget 等待满足条件的目标出现。
func (e endpoint) waitTarget(ctx context.Context, timeout time.Duration, match func(target) bool) (target, bool) {
	deadline := time.Now().Add(timeout)
	for {
		if list, err := e.targets(ctx); err == nil {
			for _, item := range list {
				if match(item) {
					return item, true
				}
			}
		}
		if time.Now().After(deadline) || ctx.Err() != nil {
			return target{}, false
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func call(ctx context.Context, wsURL, method string, params map[string]any) (map[string]any, error) {
	conn, _, err := websocket.DefaultDialer.DialContext(ctx, wsURL, nil)
	if err != nil {
		return nil, fmt.Errorf("连接调试地址失败: %w", err)
	}
	defer conn.Close()
	_ = conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	if err := conn.WriteJSON(map[string]any{"id": 1, "method": method, "params": params}); err != nil {
		return nil, err
	}
	for {
		var response struct {
			ID     int            `json:"id"`
			Result map[string]any `json:"result"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := conn.ReadJSON(&response); err != nil {
			return nil, fmt.Errorf("%s 没有应答: %w", method, err)
		}
		if response.ID != 1 {
			continue
		}
		if response.Error != nil {
			if MethodMissing(response.Error.Message) {
				return nil, fmt.Errorf("%w: %s", errMethodMissing, method)
			}
			return nil, fmt.Errorf("%s: %s", method, response.Error.Message)
		}
		return response.Result, nil
	}
}

// MethodMissing 判断 CDP 错误是否表示内核没有该方法，或者不允许通过调试端口使用它。
func MethodMissing(message string) bool {
	return strings.Contains(message, "wasn't found") || strings.Contains(message, "Method not available")
}

func evaluate(ctx context.Context, wsURL, expression string) (string, error) {
	result, err := call(ctx, wsURL, "Runtime.evaluate", map[string]any{
		"expression": expression, "returnByValue": true, "awaitPromise": true,
	})
	if err != nil {
		return "", err
	}
	if details, ok := result["exceptionDetails"]; ok && details != nil {
		return "", fmt.Errorf("页面脚本出错: %v", details)
	}
	value, _ := result["result"].(map[string]any)
	return fmt.Sprint(value["value"]), nil
}
