// Package check 实际启动一次内核，逐项检测它支持哪些能力。
//
// 全程使用无界面模式和临时用户目录，不接触任何实例的数据，也不访问外网。
package check

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"ant-chrome/backend/internal/kernel"
)

const (
	readyTimeout = 20 * time.Second
	exitTimeout  = 8 * time.Second
)

type Options struct {
	Spec       *kernel.Spec
	Executable string
	// Version 是主程序识别到的版本号，为空时用浏览器自己报告的版本。
	Version string
	Env     []string
	// ExtraArgs 是当前环境启动浏览器必须带的参数，例如容器里的 --no-sandbox。
	ExtraArgs []string
}

// Run 检测一个内核。只有内核完全启动不起来时才返回错误，单项失败记录在报告里。
func Run(ctx context.Context, options Options) (kernel.Report, error) {
	spec := options.Spec
	report := kernel.Report{Version: options.Version, Results: map[kernel.Capability]kernel.Result{}}
	if spec == nil {
		return report, fmt.Errorf("没有内核描述文件，无法检测")
	}
	report.Kernel = spec.ID
	// 启动时会切换工作目录，相对路径会失效。
	executable, err := filepath.Abs(options.Executable)
	if err != nil {
		return report, err
	}
	options.Executable = executable

	workDir, err := os.MkdirTemp("", "ant-kernel-check-")
	if err != nil {
		return report, fmt.Errorf("创建检测目录失败: %w", err)
	}
	defer removeAll(workDir)

	page, err := servePage()
	if err != nil {
		return report, err
	}
	defer page.close()

	checker := &checker{ctx: ctx, options: options, workDir: workDir, pageURL: page.url, results: report.Results}
	// 两次启动只有种子不同，用来判断种子是否真的影响指纹；其他项目只在第一次检测。
	var wg sync.WaitGroup
	var other string
	var otherErr error
	wg.Add(1)
	go func() {
		defer wg.Done()
		other, otherErr = checker.secondSeed()
	}()
	first, product, err := checker.fullPass()
	wg.Wait()
	if err != nil {
		return report, err
	}
	checker.seedResult(first, other, otherErr)
	checker.packExtension()
	report.Browser = product
	if report.Version == "" {
		_, report.Version, _ = strings.Cut(product, "/")
	}
	report.CheckedAt = time.Now()
	return report, nil
}

type checker struct {
	ctx     context.Context
	options Options
	workDir string
	pageURL string
	results map[kernel.Capability]kernel.Result
}

func (c *checker) record(capability kernel.Capability, err error) {
	switch {
	case err == nil:
		c.results[capability] = kernel.Result{Status: kernel.StatusSupported}
	case errors.Is(err, errMethodMissing), errors.Is(err, errNoEffect):
		c.results[capability] = kernel.Result{Status: kernel.StatusUnsupported, Detail: err.Error()}
	default:
		c.results[capability] = kernel.Result{Status: kernel.StatusFailed, Detail: err.Error()}
	}
}

// errNoEffect 表示操作被接受了，但没有产生效果。
var errNoEffect = errors.New("没有效果")

type session struct {
	endpoint
	cmd     *exec.Cmd
	exited  chan struct{}
	stderr  *tailBuffer
	wsURL   string
	product string
}

func (c *checker) launch(name string, extra ...string) (*session, error) {
	s, err := c.start(name, extra...)
	if errors.Is(err, errExitedEarly) && goruntime.GOOS == "linux" && !slices.Contains(c.options.ExtraArgs, noSandbox) {
		// 有些容器不允许使用沙箱，浏览器会直接退出。检测只打开本机的空白页，可以不用沙箱再试一次。
		if retried, retryErr := c.start(name, append(extra, noSandbox)...); retryErr == nil {
			return retried, nil
		}
	}
	return s, err
}

const noSandbox = "--no-sandbox"

var errExitedEarly = errors.New("内核启动后立即退出")

func (c *checker) start(name string, extra ...string) (*session, error) {
	port, err := freePort()
	if err != nil {
		return nil, err
	}
	args := []string{
		"--user-data-dir=" + filepath.Join(c.workDir, name),
		fmt.Sprintf("--remote-debugging-port=%d", port),
		"--headless=new", "--no-first-run", "--no-default-browser-check", "--no-proxy-server",
	}
	args = append(args, c.options.ExtraArgs...)
	args = append(args, extra...)
	args = append(args, "about:blank")
	launch, err := c.options.Spec.PrepareLaunch(c.options.Executable, args, c.options.Env)
	if err != nil {
		return nil, err
	}
	s := &session{endpoint: endpoint{port}, exited: make(chan struct{}), stderr: &tailBuffer{}}
	s.cmd = exec.CommandContext(c.ctx, launch.Path, launch.Args...)
	s.cmd.Dir = filepath.Dir(c.options.Executable)
	s.cmd.Env = launch.Env
	s.cmd.Stderr = s.stderr
	s.cmd.WaitDelay = 2 * time.Second
	if err := s.cmd.Start(); err != nil {
		return nil, fmt.Errorf("启动内核失败: %w", err)
	}
	go func() { _ = s.cmd.Wait(); close(s.exited) }()

	deadline := time.Now().Add(readyTimeout)
	for {
		if s.wsURL, s.product, err = s.browserWS(c.ctx); err == nil {
			return s, nil
		}
		select {
		case <-s.exited:
			return nil, fmt.Errorf("%w: %s", errExitedEarly, s.stderr.last())
		case <-c.ctx.Done():
			s.kill()
			return nil, c.ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
		if time.Now().After(deadline) {
			s.kill()
			return nil, fmt.Errorf("内核 %s 内没有打开调试端口: %w", readyTimeout, err)
		}
	}
}

func (s *session) kill() {
	_ = s.cmd.Process.Kill()
	<-s.exited
}

// close 按主程序的方式关闭浏览器，并确认进程真的退出了。
func (s *session) close(ctx context.Context) error {
	// 浏览器可能不应答就直接断开，所以只看进程有没有退出。
	_, callErr := call(ctx, s.wsURL, "Browser.close", nil)
	select {
	case <-s.exited:
		return nil
	case <-time.After(exitTimeout):
		s.kill()
		if errors.Is(callErr, errMethodMissing) {
			return callErr
		}
		return fmt.Errorf("Browser.close 之后进程 %s 内没有退出", exitTimeout)
	}
}

func (c *checker) fullPass() (fingerprint, product string, err error) {
	flagDir, cdpDir := filepath.Join(c.workDir, "ext-flag"), filepath.Join(c.workDir, "ext-cdp")
	if err := errors.Join(writeExtension(flagDir, "flag-worker.js"), writeExtension(cdpDir, "cdp-worker.js")); err != nil {
		return "", "", err
	}
	s, err := c.launch("main", "--fingerprint=20001", "--load-extension="+flagDir)
	if err != nil {
		return "", "", err
	}
	c.record(kernel.CapControl, nil)

	pageWS, err := c.checkTabs(s)
	c.record(kernel.CapTabs, err)
	if pageWS != "" {
		fingerprint, err = c.readFingerprint(pageWS)
		c.record(kernel.CapEvaluate, err)
		c.record(kernel.CapCookies, c.checkCookies(pageWS))
	} else {
		missing := errors.New("没有可用的页面")
		c.record(kernel.CapEvaluate, missing)
		c.record(kernel.CapCookies, missing)
	}
	c.record(kernel.CapExtensionFlag, c.checkWorker(s, "flag-worker.js", "--load-extension"))
	c.record(kernel.CapExtensions, c.checkLoadUnpacked(s, cdpDir))
	c.record(kernel.CapClose, s.close(c.ctx))
	return fingerprint, s.product, nil
}

func (c *checker) checkTabs(s *session) (string, error) {
	if _, err := call(c.ctx, s.wsURL, "Target.createTarget", map[string]any{"url": c.pageURL}); err != nil {
		return "", err
	}
	page, ok := s.waitTarget(c.ctx, 5*time.Second, func(t target) bool { return t.Type == "page" && t.URL == c.pageURL })
	if !ok {
		return "", fmt.Errorf("新标签页没有打开目标网址")
	}
	if _, err := call(c.ctx, page.WSURL, "Page.navigate", map[string]any{"url": c.pageURL}); err != nil {
		return page.WSURL, err
	}
	created, err := call(c.ctx, s.wsURL, "Target.createTarget", map[string]any{"url": "about:blank"})
	if err != nil {
		return page.WSURL, err
	}
	if _, err := call(c.ctx, s.wsURL, "Target.getTargets", nil); err != nil {
		return page.WSURL, err
	}
	_, err = call(c.ctx, s.wsURL, "Target.closeTarget", map[string]any{"targetId": created["targetId"]})
	return page.WSURL, err
}

func (c *checker) checkCookies(pageWS string) error {
	cookie := map[string]any{"name": "ant-kernel-check", "value": "1", "domain": "example.com", "path": "/", "secure": true}
	if _, err := call(c.ctx, pageWS, "Network.setCookies", map[string]any{"cookies": []any{cookie}}); err != nil {
		return err
	}
	stored, err := call(c.ctx, pageWS, "Network.getAllCookies", nil)
	if err != nil {
		return err
	}
	if !strings.Contains(fmt.Sprint(stored["cookies"]), "ant-kernel-check") {
		return fmt.Errorf("%w: 写入的 Cookie 读不出来", errNoEffect)
	}
	_, err = call(c.ctx, pageWS, "Network.clearBrowserCookies", nil)
	return err
}

func (c *checker) checkWorker(s *session, file, how string) error {
	_, ok := s.waitTarget(c.ctx, 3*time.Second, func(t target) bool {
		return strings.HasPrefix(t.URL, "chrome-extension://") && strings.HasSuffix(t.URL, "/"+file)
	})
	if !ok {
		return fmt.Errorf("%w: %s 之后插件没有运行", errNoEffect, how)
	}
	return nil
}

func (c *checker) checkLoadUnpacked(s *session, dir string) error {
	if _, err := call(c.ctx, s.wsURL, "Extensions.getExtensions", nil); err != nil {
		return err
	}
	if _, err := call(c.ctx, s.wsURL, "Extensions.loadUnpacked", map[string]any{"path": dir}); err != nil {
		return err
	}
	return c.checkWorker(s, "cdp-worker.js", "Extensions.loadUnpacked")
}

func (c *checker) secondSeed() (string, error) {
	s, err := c.launch("seed", "--fingerprint=70007")
	if err != nil {
		return "", err
	}
	defer func() { _ = s.close(c.ctx) }()
	if _, err := call(c.ctx, s.wsURL, "Target.createTarget", map[string]any{"url": c.pageURL}); err != nil {
		return "", err
	}
	page, ok := s.waitTarget(c.ctx, 5*time.Second, func(t target) bool { return t.Type == "page" && t.URL == c.pageURL })
	if !ok {
		return "", fmt.Errorf("检测页没有打开")
	}
	return c.readFingerprint(page.WSURL)
}

func (c *checker) seedResult(first, second string, err error) {
	switch {
	case err != nil:
		c.record(kernel.CapSeed, err)
	case first == "" || second == "":
		c.record(kernel.CapSeed, errors.New("没有读到指纹"))
	case first == second:
		c.record(kernel.CapSeed, fmt.Errorf("%w: 换种子后指纹不变", errNoEffect))
	default:
		c.record(kernel.CapSeed, nil)
	}
}

func (c *checker) packExtension() {
	dir := filepath.Join(c.workDir, "ext-pack")
	if err := writeExtension(dir, "pack-worker.js"); err != nil {
		c.record(kernel.CapPackExtension, err)
		return
	}
	ctx, cancel := context.WithTimeout(c.ctx, 15*time.Second)
	defer cancel()
	args := append([]string{
		"--pack-extension=" + dir, "--no-message-box", "--user-data-dir=" + filepath.Join(c.workDir, "pack"),
	}, c.options.ExtraArgs...)
	if goruntime.GOOS == "linux" {
		args = append(args, noSandbox) // 打包时不打开任何网页
	}
	launch, err := c.options.Spec.PrepareLaunch(c.options.Executable, args, c.options.Env)
	if err != nil {
		c.record(kernel.CapPackExtension, err)
		return
	}
	stderr := &tailBuffer{}
	cmd := exec.CommandContext(ctx, launch.Path, launch.Args...)
	cmd.Dir, cmd.Env, cmd.Stderr, cmd.WaitDelay = filepath.Dir(c.options.Executable), launch.Env, stderr, 2*time.Second
	runErr := cmd.Run()
	if _, err := os.Stat(dir + ".crx"); err == nil {
		c.record(kernel.CapPackExtension, nil)
		return
	}
	// 打包失败可能只是当前环境没有桌面，不能断定内核不支持。
	c.record(kernel.CapPackExtension, fmt.Errorf("没有生成插件包（%v）%s", runErr, stderr.last()))
}

const fingerprintScript = `(() => {
  const canvas = document.createElement('canvas'); canvas.width = 240; canvas.height = 60;
  const g = canvas.getContext('2d');
  g.font = '18px Arial'; g.fillStyle = '#f60'; g.fillRect(10, 10, 100, 30);
  g.fillStyle = '#069'; g.fillText('Ant Browser', 4, 30);
  g.strokeStyle = 'rgba(102,204,0,0.7)'; g.arc(120, 30, 20, 0, 6); g.stroke();
  const text = [canvas.toDataURL(), navigator.hardwareConcurrency, navigator.deviceMemory, screen.width, screen.height].join('|');
  let hash = 2166136261;
  for (let i = 0; i < text.length; i++) hash = Math.imul(hash ^ text.charCodeAt(i), 16777619);
  return (hash >>> 0).toString(16);
})()`

// readFingerprint 等检测页加载完再读指纹，否则脚本会在跳转前的空白页里执行。
func (c *checker) readFingerprint(pageWS string) (string, error) {
	want := "complete " + c.pageURL
	var state string
	var err error
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if state, err = evaluate(c.ctx, pageWS, "document.readyState + ' ' + location.href"); err == nil && state == want {
			return evaluate(c.ctx, pageWS, fingerprintScript)
		}
		if errors.Is(err, errMethodMissing) {
			return "", err
		}
	}
	return "", errors.Join(fmt.Errorf("检测页没有加载完成（%s）", state), err)
}

func writeExtension(dir, worker string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	manifest := fmt.Sprintf(`{"manifest_version":3,"name":"Ant Browser Check %s","version":"1.0","background":{"service_worker":%q}}`, worker, worker)
	return errors.Join(
		os.WriteFile(filepath.Join(dir, "manifest.json"), []byte(manifest), 0o644),
		os.WriteFile(filepath.Join(dir, worker), []byte("// empty\n"), 0o644),
	)
}

type pageServer struct {
	url      string
	listener net.Listener
}

// servePage 提供一个本机页面：有些内核按站点区分指纹噪声，空白页测不出来。
func servePage() (*pageServer, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("启动检测页失败: %w", err)
	}
	go func() {
		_ = http.Serve(listener, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, "<!doctype html><title>Ant Browser</title>ok")
		}))
	}()
	return &pageServer{url: fmt.Sprintf("http://%s/", listener.Addr()), listener: listener}, nil
}

func (p *pageServer) close() { _ = p.listener.Close() }

func freePort() (int, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, fmt.Errorf("分配调试端口失败: %w", err)
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port, nil
}

// removeAll 删除检测目录。Windows 上浏览器退出后文件句柄会晚一点释放，所以多试几次。
func removeAll(dir string) {
	for range 10 {
		if os.RemoveAll(dir) == nil {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// tailBuffer 只保留最后一段错误输出，用来说明启动失败的原因。
type tailBuffer struct {
	mu   sync.Mutex
	data []byte
}

func (b *tailBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.data = append(b.data, p...)
	if len(b.data) > 2048 {
		b.data = b.data[len(b.data)-2048:]
	}
	return len(p), nil
}

func (b *tailBuffer) last() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	lines := strings.Split(strings.TrimSpace(string(b.data)), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}
