// Package kerneltest 提供测试用的假内核：一个只实现最少 CDP 的进程。
//
// 它同时说明了适配器至少要做到什么：在 --remote-debugging-port 上应答 /json/version、/json/list
// 和几个 CDP 方法，收到 Browser.close 后退出。做到这些，主程序的启动、Cookie、停止就能正常工作。
package kerneltest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/gorilla/websocket"
)

const (
	envFake       = "ANT_FAKE_KERNEL"
	envLog        = "ANT_FAKE_LOG"
	envExtensions = "ANT_FAKE_EXTENSIONS"
)

// Main 供 TestMain 调用：当前进程是假内核时运行它并返回 true。
func Main() bool {
	if os.Getenv(envFake) != "1" {
		return false
	}
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return true
}

// Install 在 dir 里放一个会启动假内核的脚本，返回启动记录文件。extensions 决定是否支持运行中加载插件。
func Install(t testing.TB, dir, name string, extensions bool) (logPath string) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	logPath = filepath.Join(dir, name+".log")
	support := "0"
	if extensions {
		support = "1"
	}
	script := fmt.Sprintf("#!/bin/sh\n%s=1 %s='%s' %s=%s exec '%s' \"$@\"\n", envFake, envLog, logPath, envExtensions, support, self)
	if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return logPath
}

// Launches 返回每次启动时的命令行参数。
func Launches(t testing.TB, logPath string) [][]string {
	t.Helper()
	data, err := os.ReadFile(logPath)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var launches [][]string
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var args []string
		if err := json.Unmarshal([]byte(line), &args); err != nil {
			t.Fatal(err)
		}
		launches = append(launches, args)
	}
	return launches
}

type fake struct {
	mu         sync.Mutex
	addr       string
	targets    []map[string]any
	cookies    []any
	extensions bool
	done       chan struct{}
}

func run(args []string) error {
	if line, err := json.Marshal(args); err == nil && os.Getenv(envLog) != "" {
		file, err := os.OpenFile(os.Getenv(envLog), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return err
		}
		_, _ = file.Write(append(line, '\n'))
		_ = file.Close()
	}
	port := ""
	for _, arg := range args {
		if value, ok := strings.CutPrefix(arg, "--remote-debugging-port="); ok {
			port = value
		}
	}
	if port == "" {
		return nil
	}
	f := &fake{addr: "127.0.0.1:" + port, extensions: os.Getenv(envExtensions) == "1", done: make(chan struct{})}
	f.create("about:blank")
	mux := http.NewServeMux()
	mux.HandleFunc("/json/version", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"Browser": "Fake/1.2.3.4", "webSocketDebuggerUrl": "ws://" + f.addr + "/devtools/browser"})
	})
	list := func(w http.ResponseWriter, _ *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		_ = json.NewEncoder(w).Encode(f.targets)
	}
	mux.HandleFunc("/json", list)
	mux.HandleFunc("/json/list", list)
	mux.HandleFunc("/devtools/", f.serveWS)
	failed := make(chan error, 1)
	go func() { failed <- http.ListenAndServe(f.addr, mux) }()
	select {
	case err := <-failed:
		return err
	case <-f.done:
		return nil
	}
}

func (f *fake) create(url string) string {
	id := fmt.Sprintf("T%d", len(f.targets)+1)
	f.targets = append(f.targets, map[string]any{
		"id": id, "targetId": id, "type": "page", "url": url, "webSocketDebuggerUrl": "ws://" + f.addr + "/devtools/page/" + id,
	})
	return id
}

func (f *fake) serveWS(w http.ResponseWriter, r *http.Request) {
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()
	for {
		var request struct {
			ID     int            `json:"id"`
			Method string         `json:"method"`
			Params map[string]any `json:"params"`
		}
		if conn.ReadJSON(&request) != nil {
			return
		}
		response := map[string]any{"id": request.ID}
		if result, ok := f.handle(request.Method, request.Params); ok {
			response["result"] = result
		} else {
			response["error"] = map[string]any{"code": -32601, "message": fmt.Sprintf("'%s' wasn't found", request.Method)}
		}
		_ = conn.WriteJSON(response)
		if request.Method == "Browser.close" {
			close(f.done)
			return
		}
	}
}

func (f *fake) handle(method string, params map[string]any) (map[string]any, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch method {
	case "Browser.close", "Page.navigate", "Target.closeTarget":
	case "Target.createTarget":
		url, _ := params["url"].(string)
		return map[string]any{"targetId": f.create(url)}, true
	case "Target.getTargets":
		return map[string]any{"targetInfos": f.targets}, true
	case "Network.setCookies":
		f.cookies, _ = params["cookies"].([]any)
	case "Network.getAllCookies":
		return map[string]any{"cookies": f.cookies}, true
	case "Network.clearBrowserCookies":
		f.cookies = nil
	case "Extensions.getExtensions":
		return map[string]any{"extensions": []any{}}, f.extensions
	default:
		return nil, false
	}
	return map[string]any{}, true
}
