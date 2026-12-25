package browser

import "strings"

// InstanceProxyChangeLog 记录一次实例代理变更（自动故障切换、绑定自愈等）。
// 变更只以当前状态覆盖写无法回答"切换过几次、什么时候从哪个节点切到哪个节点"，
// 因此单独落库留痕，供前端「实例变更记录」查看。
type InstanceProxyChangeLog struct {
	ID          int64  `json:"id"`
	At          string `json:"at"`
	ProfileID   string `json:"profileId"`
	ProfileName string `json:"profileName"`
	GroupID     string `json:"groupId"`
	GroupName   string `json:"groupName"`
	FromProxyID string `json:"fromProxyId"`
	ToProxyID   string `json:"toProxyId"`
	Kind        string `json:"kind"`
	Trigger     string `json:"trigger"`
	Status      string `json:"status"`
	Detail      string `json:"detail"`
}

const (
	InstanceProxyChangeFailover = "failover"
	InstanceProxyChangeHeal     = "binding_heal"
	InstanceProxyChangeSuccess  = "success"
	InstanceProxyChangeFailed   = "failed"
	InstanceProxyChangeBlocked  = "blocked"
)

// InstanceProxyChangeLogDAO 实例代理变更记录持久化接口。
type InstanceProxyChangeLogDAO interface {
	Insert(entry InstanceProxyChangeLog) error
	List(limit int) ([]InstanceProxyChangeLog, error)
	Clear() error
}

func NormalizeInstanceProxyChangeStatus(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case InstanceProxyChangeSuccess, InstanceProxyChangeFailed, InstanceProxyChangeBlocked:
		return strings.ToLower(strings.TrimSpace(value))
	default:
		return InstanceProxyChangeFailed
	}
}
