package kernel

import (
	"fmt"
	"os"
	"path/filepath"
	goruntime "runtime"
)

// 适配器进程能读到的环境变量。
const (
	EnvKernelID         = "ANT_KERNEL_ID"
	EnvKernelExecutable = "ANT_KERNEL_EXECUTABLE"
)

// Launch 是启动一个浏览器进程需要的全部信息。
type Launch struct {
	Path string
	Args []string
	// Env 为 nil 表示直接继承当前进程的环境。
	Env []string
}

// PrepareLaunch 把主程序按 Chromium 习惯准备的启动信息转换成本内核实际要用的。
//
// 有适配器时启动的是适配器：参数保持 Chromium 的写法，真正的浏览器路径放在环境变量里。
// 适配器需要在 --remote-debugging-port 指定的端口上应答 CDP，并在 Browser.close 后退出；
// 命令行里保留 --user-data-dir，主程序靠它找回还在运行的实例。
func (s *Spec) PrepareLaunch(exe string, args, env []string) (Launch, error) {
	launch := Launch{Path: exe, Args: args}
	if s == nil {
		return launch, nil
	}
	launch.Args = s.AdaptArgs(args)
	overrides, _ := s.SanitizeEnv(env)
	if len(s.Adapter) > 0 {
		adapter, err := s.adapterPath()
		if err != nil {
			return Launch{}, err
		}
		launch.Path = adapter
		overrides = append(overrides, EnvKernelID+"="+s.ID, EnvKernelExecutable+"="+exe)
	}
	if len(overrides) > 0 {
		launch.Env = MergeEnv(os.Environ(), overrides)
	}
	return launch, nil
}

func (s *Spec) adapterPath() (string, error) {
	relative := s.Adapter[goruntime.GOOS]
	if relative == "" {
		return "", fmt.Errorf("内核 %s 没有提供当前平台（%s）的适配器", s.Name, goruntime.GOOS)
	}
	path := filepath.Join(s.Dir, filepath.FromSlash(relative))
	if info, err := os.Stat(path); err != nil || info.IsDir() {
		return "", fmt.Errorf("内核 %s 的适配器不存在：%s", s.Name, path)
	}
	return path, nil
}
