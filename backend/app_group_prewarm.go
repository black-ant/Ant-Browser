package backend

import (
	"fmt"
	"strings"

	"ant-chrome/backend/internal/logger"
)

// GroupPrewarmConfig 分组级「预热代理隧道」配置。
// 实体分组以 group_name 为键；虚拟分组的开关保存在 browser_proxy_virtual_groups 表。
type GroupPrewarmConfig struct {
	GroupName            string `json:"groupName"`
	PrewarmTunnelOnLaunch bool  `json:"prewarmTunnelOnLaunch"`
}

// GroupPrewarmConfigList 返回实体分组的预热代理隧道配置列表。
// 未配置的实体分组默认关闭（零流量），不强制写入表。
func (a *App) GroupPrewarmConfigList() []GroupPrewarmConfig {
	result := make([]GroupPrewarmConfig, 0)
	if a == nil || a.db == nil || a.db.GetConn() == nil {
		return result
	}
	rows, err := a.db.GetConn().Query(`SELECT group_name, prewarm_tunnel_on_launch FROM browser_group_prewarm_config`)
	if err != nil {
		logger.New("Browser").Warn("读取实体分组预热配置失败", logger.F("error", err.Error()))
		return result
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		var flag int
		if err := rows.Scan(&name, &flag); err != nil {
			continue
		}
		result = append(result, GroupPrewarmConfig{GroupName: name, PrewarmTunnelOnLaunch: flag != 0})
	}
	return result
}

// SaveGroupPrewarmConfig 保存单个实体分组的预热代理隧道开关。
func (a *App) SaveGroupPrewarmConfig(groupName string, enabled bool) error {
	name := strings.TrimSpace(groupName)
	if name == "" {
		return fmt.Errorf("分组名称不能为空")
	}
	if a == nil || a.db == nil || a.db.GetConn() == nil {
		return fmt.Errorf("应用未初始化，无法保存分组预热配置")
	}
	flag := 0
	if enabled {
		flag = 1
	}
	_, err := a.db.GetConn().Exec(`
		INSERT INTO browser_group_prewarm_config (group_name, prewarm_tunnel_on_launch)
		VALUES (?, ?)
		ON CONFLICT(group_name) DO UPDATE SET prewarm_tunnel_on_launch = excluded.prewarm_tunnel_on_launch`,
		name, flag)
	if err != nil {
		return fmt.Errorf("保存分组预热配置失败: %w", err)
	}
	return nil
}

// resolvePrewarmVirtualGroupID 返回实例绑定的虚拟分组 ID（若绑定的是虚拟分组）。
func (a *App) resolvePrewarmVirtualGroupID(profile *BrowserProfile) string {
	if a == nil || profile == nil {
		return ""
	}
	proxyID := strings.TrimSpace(profile.ProxyId)
	if proxyID == "" {
		return ""
	}
	if _, ok := a.findProxyVirtualGroupByID(proxyID); ok {
		return proxyID
	}
	return ""
}

// resolvePrewarmGroupName 返回实例绑定代理所属的实体分组名。
func (a *App) resolvePrewarmGroupName(profile *BrowserProfile) string {
	if a == nil || profile == nil {
		return ""
	}
	proxyID := strings.TrimSpace(profile.ProxyId)
	if proxyID == "" {
		return ""
	}
	for _, item := range a.getLatestProxies() {
		if strings.EqualFold(strings.TrimSpace(item.ProxyId), proxyID) {
			return strings.TrimSpace(item.GroupName)
		}
	}
	return ""
}

// SaveVirtualGroupPrewarmConfig 仅更新虚拟分组的预热代理隧道开关，
// 不触发完整分组保存（避免重置轮询游标、改写成员或偏好节点）。
func (a *App) SaveVirtualGroupPrewarmConfig(groupId string, enabled bool) error {
	id := strings.TrimSpace(groupId)
	if id == "" {
		return fmt.Errorf("虚拟分组 ID 不能为空")
	}
	if a == nil || a.db == nil || a.db.GetConn() == nil {
		return fmt.Errorf("应用未初始化，无法保存分组预热配置")
	}
	flag := 0
	if enabled {
		flag = 1
	}
	result, err := a.db.GetConn().Exec(
		`UPDATE browser_proxy_virtual_groups SET prewarm_tunnel_on_launch = ? WHERE group_id = ?`,
		flag, id)
	if err != nil {
		return fmt.Errorf("保存虚拟分组预热配置失败: %w", err)
	}
	affected, err := result.RowsAffected()
	if err == nil && affected == 0 {
		return fmt.Errorf("未找到虚拟分组：%s", id)
	}
	return nil
}

// shouldPrewarmGroup 判断实例启动时是否应为所属分组预热代理隧道。
// groupName 为实体分组名，virtualGroupID 为绑定的虚拟分组 ID（二选一）。
// 仅当对应分组显式开启预热时才返回 true，默认关闭、零流量。
func (a *App) shouldPrewarmGroup(groupName string, virtualGroupID string) bool {
	if a == nil || a.db == nil || a.db.GetConn() == nil {
		return false
	}
	virtualGroupID = strings.TrimSpace(virtualGroupID)
	if virtualGroupID != "" {
		var flag int
		err := a.db.GetConn().QueryRow(
			`SELECT COALESCE(prewarm_tunnel_on_launch, 0) FROM browser_proxy_virtual_groups WHERE group_id = ?`,
			virtualGroupID).Scan(&flag)
		if err == nil {
			return flag != 0
		}
		// 若按 ID 未命中，回退按名称匹配
	}
	name := strings.TrimSpace(groupName)
	if name == "" {
		return false
	}
	var flag int
	err := a.db.GetConn().QueryRow(
		`SELECT COALESCE(prewarm_tunnel_on_launch, 0) FROM browser_group_prewarm_config WHERE group_name = ? COLLATE NOCASE`,
		name).Scan(&flag)
	if err == nil {
		return flag != 0
	}
	// 虚拟分组按名称匹配的兜底
	var vflag int
	if err := a.db.GetConn().QueryRow(
		`SELECT COALESCE(prewarm_tunnel_on_launch, 0) FROM browser_proxy_virtual_groups WHERE group_name = ? COLLATE NOCASE`,
		name).Scan(&vflag); err == nil {
		return vflag != 0
	}
	return false
}
