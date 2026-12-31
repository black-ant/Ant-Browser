//go:build !windows

package backend

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// revealFileInFileManager 在系统文件管理器中定位文件。
func revealFileInFileManager(path string) error {
	if runtime.GOOS == "darwin" {
		if err := exec.Command("open", "-R", path).Start(); err != nil {
			return fmt.Errorf("打开文件位置失败: %w", err)
		}
		return nil
	}
	if err := exec.Command("xdg-open", filepath.Dir(path)).Start(); err != nil {
		return fmt.Errorf("打开文件位置失败: %w", err)
	}
	return nil
}

// openFolderInFileManager 在系统文件管理器中打开指定目录。
func openFolderInFileManager(dir string) error {
	if runtime.GOOS == "darwin" {
		if err := exec.Command("open", dir).Start(); err != nil {
			return fmt.Errorf("打开文件夹失败: %w", err)
		}
		return nil
	}
	if err := exec.Command("xdg-open", dir).Start(); err != nil {
		return fmt.Errorf("打开文件夹失败: %w", err)
	}
	return nil
}

// defaultDownloadFolder 返回当前用户的默认下载目录（Linux 优先读取 XDG 用户目录配置）。
func defaultDownloadFolder() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if runtime.GOOS == "linux" {
		if dir := linuxXDGDownloadDir(home); dir != "" {
			return dir, nil
		}
	}
	return filepath.Join(home, "Downloads"), nil
}

func linuxXDGDownloadDir(home string) string {
	configDir := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME"))
	if configDir == "" {
		configDir = filepath.Join(home, ".config")
	}
	data, err := os.ReadFile(filepath.Join(configDir, "user-dirs.dirs"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "XDG_DOWNLOAD_DIR=") {
			continue
		}
		value := strings.TrimSpace(strings.TrimPrefix(line, "XDG_DOWNLOAD_DIR="))
		value = strings.Trim(value, "\"")
		value = strings.ReplaceAll(value, "$HOME", home)
		if value != "" && strings.HasPrefix(value, "/") {
			return value
		}
		return ""
	}
	return ""
}
