package browser

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

const instanceProxyChangeLogColumns = `
	COALESCE(id, 0), COALESCE(at, ''), COALESCE(profile_id, ''), COALESCE(profile_name, ''),
	COALESCE(group_id, ''), COALESCE(group_name, ''), COALESCE(from_proxy_id, ''), COALESCE(to_proxy_id, ''),
	COALESCE(kind, ''), COALESCE(trigger, ''), COALESCE(status, ''), COALESCE(detail, '')`

// SQLiteInstanceProxyChangeLogDAO 基于 SQLite 的实例代理变更记录实现。
type SQLiteInstanceProxyChangeLogDAO struct {
	db *sql.DB
}

func NewSQLiteInstanceProxyChangeLogDAO(db *sql.DB) *SQLiteInstanceProxyChangeLogDAO {
	return &SQLiteInstanceProxyChangeLogDAO{db: db}
}

func (d *SQLiteInstanceProxyChangeLogDAO) Insert(entry InstanceProxyChangeLog) error {
	entry.At = strings.TrimSpace(entry.At)
	if entry.At == "" {
		entry.At = time.Now().Format(time.RFC3339)
	}
	entry.Status = NormalizeInstanceProxyChangeStatus(entry.Status)
	_, err := d.db.Exec(`
		INSERT INTO browser_instance_proxy_change_log (
			at, profile_id, profile_name, group_id, group_name,
			from_proxy_id, to_proxy_id, kind, trigger, status, detail
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		entry.At, entry.ProfileID, entry.ProfileName, entry.GroupID, entry.GroupName,
		entry.FromProxyID, entry.ToProxyID, entry.Kind, entry.Trigger, entry.Status, entry.Detail)
	if err != nil {
		return fmt.Errorf("保存实例代理变更记录失败: %w", err)
	}
	return nil
}

func (d *SQLiteInstanceProxyChangeLogDAO) List(limit int) ([]InstanceProxyChangeLog, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := d.db.Query(`SELECT `+instanceProxyChangeLogColumns+`
		FROM browser_instance_proxy_change_log
		ORDER BY id DESC
		LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("查询实例代理变更记录失败: %w", err)
	}
	defer rows.Close()
	entries := make([]InstanceProxyChangeLog, 0)
	for rows.Next() {
		var item InstanceProxyChangeLog
		if err := rows.Scan(
			&item.ID, &item.At, &item.ProfileID, &item.ProfileName,
			&item.GroupID, &item.GroupName, &item.FromProxyID, &item.ToProxyID,
			&item.Kind, &item.Trigger, &item.Status, &item.Detail,
		); err != nil {
			return nil, fmt.Errorf("读取实例代理变更记录失败: %w", err)
		}
		entries = append(entries, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历实例代理变更记录失败: %w", err)
	}
	return entries, nil
}

func (d *SQLiteInstanceProxyChangeLogDAO) Clear() error {
	if _, err := d.db.Exec(`DELETE FROM browser_instance_proxy_change_log`); err != nil {
		return fmt.Errorf("清空实例代理变更记录失败: %w", err)
	}
	return nil
}
