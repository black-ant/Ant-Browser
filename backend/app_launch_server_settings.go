package backend

import (
	"fmt"
	"net"
	"strconv"
	"strings"

	"ant-chrome/backend/internal/launchcode"
	"ant-chrome/backend/internal/logger"
)

// SaveLaunchServerSettings 保存监听地址与端口；host 只接受 127.0.0.1 与 0.0.0.0。
func (a *App) SaveLaunchServerSettings(host string, port int) (map[string]interface{}, error) {
	if a.config == nil {
		return nil, fmt.Errorf("launch server config is not initialized")
	}
	if port < 1 || port > 65535 {
		return nil, fmt.Errorf("端口必须在 1-65535 之间")
	}
	host = normalizeLaunchServerHost(host)
	if host == "" {
		return nil, fmt.Errorf("监听地址不合法，仅支持 127.0.0.1 或 0.0.0.0")
	}

	currentHost, currentPort := "", 0
	if a.launchServer != nil {
		currentHost = a.launchServer.Host()
		currentPort = a.launchServer.Port()
	}
	changed := currentHost != host || currentPort != port
	// 端口没变时旧服务仍占着该端口，跳过预检，交给重启流程先停后启。
	if changed && currentPort != port {
		if err := ensureLaunchServerPortAvailable(host, port); err != nil {
			return nil, err
		}
	}

	previousHost := a.config.LaunchServer.Host
	previousPort := a.config.LaunchServer.Port
	a.config.LaunchServer.Host = host
	a.config.LaunchServer.Port = port
	if err := a.config.Save(a.resolveAppPath("config.yaml")); err != nil {
		a.config.LaunchServer.Host = previousHost
		a.config.LaunchServer.Port = previousPort
		return nil, err
	}

	if changed {
		if err := a.restartLaunchServer(host, port); err != nil {
			a.config.LaunchServer.Host = previousHost
			a.config.LaunchServer.Port = previousPort
			_ = a.config.Save(a.resolveAppPath("config.yaml"))
			return nil, err
		}
	}

	return a.GetLaunchServerInfo(), nil
}

// normalizeLaunchServerHost 只接受本机回环与通配监听地址，空值按 127.0.0.1 处理。
func normalizeLaunchServerHost(host string) string {
	host = strings.TrimSpace(host)
	switch {
	case host == "", strings.EqualFold(host, "localhost"), host == "127.0.0.1":
		return "127.0.0.1"
	case host == "0.0.0.0":
		return "0.0.0.0"
	default:
		return ""
	}
}

func ensureLaunchServerPortAvailable(host string, port int) error {
	listener, err := net.Listen("tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	if err != nil {
		return fmt.Errorf("端口 %d 不可用: %w", port, err)
	}
	return listener.Close()
}

func (a *App) restartLaunchServer(host string, port int) error {
	log := logger.New("LaunchServer")
	previousServer := a.launchServer
	if previousServer != nil {
		if err := previousServer.Stop(); err != nil {
			return fmt.Errorf("停止 LaunchServer 失败: %w", err)
		}
	}

	server := launchcode.NewLaunchServer(a.launchCodeSvc, a, a.browserMgr, host, port)
	server.SetAPIAuthConfig(launchcode.APIAuthConfig{
		Enabled: a.config.LaunchServer.Auth.Enabled,
		APIKey:  a.config.LaunchServer.Auth.APIKey,
		Header:  a.config.LaunchServer.Auth.Header,
	})
	if err := server.Start(); err != nil {
		if previousServer != nil {
			if restoreErr := previousServer.Start(); restoreErr != nil {
				a.launchServer = nil
				return fmt.Errorf("启动 LaunchServer 失败: %w；恢复旧 LaunchServer 失败: %v", err, restoreErr)
			}
			a.launchServer = previousServer
		}
		return fmt.Errorf("启动 LaunchServer 失败: %w", err)
	}
	a.launchServer = server
	log.Info("LaunchServer 监听已切换", logger.F("host", server.Host()), logger.F("port", server.Port()))
	return nil
}
