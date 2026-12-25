package kernel

import "strings"

// SanitizeEnv 只保留描述文件允许的环境变量，返回通过的条目和被拒绝的键名。
// 不设白名单的话，内核配置就能改写 PATH、代理等变量，影响实例的实际出口。
func (s *Spec) SanitizeEnv(entries []string) (accepted, rejected []string) {
	for _, entry := range entries {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		key, _, ok := strings.Cut(entry, "=")
		key = strings.TrimSpace(key)
		switch {
		case !ok || key == "":
			rejected = append(rejected, entry)
		case s.allowsEnv(key):
			accepted = append(accepted, entry)
		default:
			rejected = append(rejected, key)
		}
	}
	return accepted, rejected
}

func (s *Spec) allowsEnv(key string) bool {
	if s == nil {
		return false
	}
	key = strings.ToUpper(key)
	for _, prefix := range s.Env {
		if prefix = strings.ToUpper(prefix); strings.HasPrefix(key, prefix) && len(key) > len(prefix) {
			return true
		}
	}
	return false
}

// MergeEnv 把 overrides 合并进 base，同名键以 overrides 为准。
// 键名统一按大写比较：Windows 的环境变量不区分大小写，否则会出现两份同名条目。
func MergeEnv(base, overrides []string) []string {
	replace := make(map[string]string, len(overrides))
	order := make([]string, 0, len(overrides))
	for _, entry := range overrides {
		key := envKey(entry)
		if key == "" {
			continue
		}
		if _, exists := replace[key]; !exists {
			order = append(order, key)
		}
		replace[key] = entry
	}
	merged := make([]string, 0, len(base)+len(order))
	for _, entry := range base {
		if _, overridden := replace[envKey(entry)]; !overridden {
			merged = append(merged, entry)
		}
	}
	for _, key := range order {
		merged = append(merged, replace[key])
	}
	return merged
}

func envKey(entry string) string {
	key, _, ok := strings.Cut(entry, "=")
	if !ok {
		return ""
	}
	return strings.ToUpper(strings.TrimSpace(key))
}
