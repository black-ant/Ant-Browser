//go:build windows

package backend

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

// revealFileInFileManager 在资源管理器中定位文件（打开所在目录并选中）。
// explorer /select, 即使执行成功也常返回非 0 退出码，因此只校验是否成功启动。
func revealFileInFileManager(path string) error {
	if err := exec.Command("explorer.exe", "/select,", path).Start(); err != nil {
		return fmt.Errorf("打开文件位置失败: %w", err)
	}
	return nil
}

// openFolderInFileManager 在资源管理器中打开指定目录。
func openFolderInFileManager(dir string) error {
	if err := exec.Command("explorer.exe", dir).Start(); err != nil {
		return fmt.Errorf("打开文件夹失败: %w", err)
	}
	return nil
}

// defaultDownloadFolder 读取当前用户的默认下载目录（支持 OneDrive/重定向后的路径）。
func defaultDownloadFolder() (string, error) {
	if path, err := windows.KnownFolderPath(windows.FOLDERID_Downloads, 0); err == nil && strings.TrimSpace(path) != "" {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Downloads"), nil
}
