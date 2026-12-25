package config

import "ant-chrome/backend/internal/kernel"

// NormalizeCoreBackend 归一化内核类型：空值按默认内核 fingerprint-chromium 处理，别名转成标准 id。
// 不认识的类型原样保留，见 kernel.Registry.Normalize。
func NormalizeCoreBackend(value string) string {
	return kernel.Default().Normalize(value)
}
