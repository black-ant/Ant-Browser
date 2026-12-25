package browser

import (
	"encoding/json"
	"strings"
)

// marshalCoreEnv 将环境变量列表序列化为 JSON 文本，空列表统一存 "[]"。
func marshalCoreEnv(env []string) string {
	normalized := normalizeCoreEnvEntries(env)
	if len(normalized) == 0 {
		return "[]"
	}
	data, err := json.Marshal(normalized)
	if err != nil {
		return "[]"
	}
	return string(data)
}

// unmarshalCoreEnv 解析环境变量 JSON 文本；非法内容按空列表处理，避免坏数据阻塞内核读取。
func unmarshalCoreEnv(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "[]" {
		return nil
	}
	var env []string
	if err := json.Unmarshal([]byte(raw), &env); err != nil {
		return nil
	}
	return normalizeCoreEnvEntries(env)
}

func normalizeCoreEnvEntries(env []string) []string {
	if len(env) == 0 {
		return nil
	}
	normalized := make([]string, 0, len(env))
	for _, item := range env {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			normalized = append(normalized, trimmed)
		}
	}
	if len(normalized) == 0 {
		return nil
	}
	return normalized
}
