package backend

import (
	"fmt"
	"net"
	"strconv"

	"ant-chrome/backend/internal/config"
	"ant-chrome/backend/internal/launchcode"
	"ant-chrome/backend/internal/logger"
)

func (a *App) SaveLaunchServerSettings(port int, listenHost string) (map[string]interface{}, error) {
	if a.config == nil {
		return nil, fmt.Errorf("launch server config is not initialized")
	}
	if port < 1 || port > 65535 {
		return nil, fmt.Errorf("端口必须在 1-65535 之间")
	}
	host, err := config.NormalizeLaunchServerListenHost(listenHost)
	if err != nil {
		return nil, err
	}

	currentPort := 0
	currentHost := config.LaunchServerListenHost(a.config.LaunchServer.ListenHost)
	if a.launchServer != nil {
		currentPort = a.launchServer.Port()
		currentHost = a.launchServer.ListenHost()
	}
	portChanged := currentPort != port
	hostChanged := currentHost != host
	if portChanged {
		if err := ensureLaunchServerPortAvailable(host, port); err != nil {
			return nil, err
		}
	}

	previousPort := a.config.LaunchServer.Port
	previousHost := a.config.LaunchServer.ListenHost
	a.config.LaunchServer.Port = port
	a.config.LaunchServer.ListenHost = host
	if err := a.config.Save(a.resolveAppPath("config.yaml")); err != nil {
		a.config.LaunchServer.Port = previousPort
		a.config.LaunchServer.ListenHost = previousHost
		return nil, err
	}

	if a.launchServer != nil && (portChanged || hostChanged) {
		if err := a.restartLaunchServer(port, host); err != nil {
			a.config.LaunchServer.Port = previousPort
			a.config.LaunchServer.ListenHost = previousHost
			_ = a.config.Save(a.resolveAppPath("config.yaml"))
			return nil, err
		}
	}

	return a.GetLaunchServerInfo(), nil
}

func ensureLaunchServerPortAvailable(listenHost string, port int) error {
	host := config.LaunchServerListenHost(listenHost)
	listener, err := net.Listen("tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	if err != nil {
		return fmt.Errorf("端口 %d 不可用: %w", port, err)
	}
	return listener.Close()
}

func (a *App) restartLaunchServer(port int, listenHost string) error {
	log := logger.New("LaunchServer")
	previousServer := a.launchServer
	if previousServer != nil {
		if err := previousServer.Stop(); err != nil {
			return fmt.Errorf("停止 LaunchServer 失败: %w", err)
		}
	}

	server := launchcode.NewLaunchServerWithHost(a.launchCodeSvc, a, a.browserMgr, port, listenHost)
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
	log.Info("LaunchServer 已切换监听",
		logger.F("listen_host", server.ListenHost()),
		logger.F("port", server.Port()),
		logger.F("base_url", server.BaseURL()),
	)
	return nil
}
