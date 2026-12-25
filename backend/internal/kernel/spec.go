package kernel

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	goruntime "runtime"
	"strings"
)

// Protocol 是内核自身的控制协议。主程序只通过调试端口说 CDP，其他协议必须由适配器翻译。
type Protocol string

const (
	ProtocolCDP     Protocol = "cdp"
	ProtocolBiDi    Protocol = "bidi"
	ProtocolJuggler Protocol = "juggler"
)

// FingerprintMode 决定指纹参数由谁处理。
type FingerprintMode string

const (
	// FingerprintDefault 沿用内置的参数能力表，本包不介入。
	FingerprintDefault FingerprintMode = "default"
	// FingerprintRules 按描述文件里的 args 规则处理。
	FingerprintRules FingerprintMode = "rules"
	// FingerprintNone 表示内核不能改指纹，所有指纹参数都不下发。
	FingerprintNone FingerprintMode = "none"
)

// ArgAction 是一条参数规则的处理方式。
type ArgAction string

const (
	ArgKeep    ArgAction = "keep"    // 支持，原样下发
	ArgRename  ArgAction = "rename"  // 支持，但参数名不同
	ArgDrop    ArgAction = "drop"    // 不支持，不下发
	ArgIgnored ArgAction = "ignored" // 不支持，但仍原样下发，适合内核会忽略、以后的版本可能支持的参数
)

// ArgRule 描述通用参数在某种内核上的处理方式。
// 通用参数名沿用 fingerprint-chromium 的写法，已保存的实例配置不需要迁移。
type ArgRule struct {
	Name   string    `json:"name"`
	Label  string    `json:"label,omitempty"`
	Action ArgAction `json:"action,omitempty"`
	// To 是改名后的参数。带 "=" 时连同取值一起替换，否则保留原值。
	To   string `json:"to,omitempty"`
	Hint string `json:"hint,omitempty"`
}

// Supported 表示该参数在内核上能生效。
func (r ArgRule) Supported() bool { return r.Action == ArgKeep || r.Action == ArgRename }

// SeedRule 约束自动补齐的指纹种子。Min、Max 都为 0 时不限制区间。
type SeedRule struct {
	Min int `json:"min,omitempty"`
	Max int `json:"max,omitempty"`
}

type FingerprintSpec struct {
	Mode FingerprintMode `json:"mode"`
	Seed SeedRule        `json:"seed,omitempty"`
	Args []ArgRule       `json:"args,omitempty"`
	// Expect 指明检测页上每个期望值取自哪些参数，按顺序取第一个有值的。
	Expect map[string][]string `json:"expect,omitempty"`
}

// VersionSpec 描述怎样识别内核版本。各来源按 dirName、manifest、command 的顺序尝试。
type VersionSpec struct {
	// DirName 是匹配目录名的正则，第一个分组是版本号。
	// 目录下有多个匹配的子目录时使用版本最高的那个，可执行文件也从同一目录里找。
	DirName string `json:"dirName,omitempty"`
	// Manifest 为 true 时读取 manifest.json 或 <版本号>.manifest。
	Manifest bool `json:"manifest,omitempty"`
	// Command 为 true 时运行“内核 --version”。Windows 的 Chromium 会直接打开窗口，所以在 Windows 上不使用。
	Command bool `json:"command,omitempty"`

	dirName *regexp.Regexp
}

type DetectSpec struct {
	// DirName 匹配内核目录名；不填时使用 version.dirName。
	DirName string `json:"dirName,omitempty"`

	dirName *regexp.Regexp
}

// Spec 是一份内核描述文件。
type Spec struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Homepage    string   `json:"homepage,omitempty"`
	Aliases     []string `json:"aliases,omitempty"`
	Protocol    Protocol `json:"protocol,omitempty"`
	// Executable 按 GOOS 列出可执行文件名，可以带子路径。
	Executable map[string][]string `json:"executable,omitempty"`
	Version    VersionSpec         `json:"version,omitempty"`
	Detect     DetectSpec          `json:"detect,omitempty"`
	// Env 是允许在内核配置里注入的环境变量前缀。
	Env         []string        `json:"env,omitempty"`
	EnvExample  []string        `json:"envExample,omitempty"`
	Fingerprint FingerprintSpec `json:"fingerprint"`
	// Adapter 按 GOOS 列出适配器程序（相对描述文件所在目录）。
	Adapter map[string]string `json:"adapter,omitempty"`
	// Notes 显示在实例编辑页的指纹面板上。
	Notes []string `json:"notes,omitempty"`

	// Dir 是描述文件所在目录，内置内核为空。
	Dir     string `json:"-"`
	Builtin bool   `json:"-"`

	args map[string]ArgRule
}

var idPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

// Parse 解析并校验一份描述文件。未知字段会报错，避免拼错字段名却没有任何提示。
func Parse(data []byte) (*Spec, error) {
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	var spec Spec
	if err := decoder.Decode(&spec); err != nil {
		return nil, fmt.Errorf("解析 kernel.json 失败: %w", err)
	}
	if err := spec.init(); err != nil {
		return nil, err
	}
	return &spec, nil
}

func (s *Spec) init() error {
	if !idPattern.MatchString(s.ID) {
		return fmt.Errorf("内核 id %q 无效：只能用小写字母、数字、下划线和连字符", s.ID)
	}
	if strings.TrimSpace(s.Name) == "" {
		return fmt.Errorf("内核 %s 缺少 name", s.ID)
	}
	switch s.Protocol {
	case "":
		s.Protocol = ProtocolCDP
	case ProtocolCDP, ProtocolBiDi, ProtocolJuggler:
	default:
		return fmt.Errorf("内核 %s 的 protocol %q 无效", s.ID, s.Protocol)
	}
	if s.Protocol != ProtocolCDP && len(s.Adapter) == 0 {
		return fmt.Errorf("内核 %s 使用 %s 协议，必须提供 adapter", s.ID, s.Protocol)
	}
	for goos, adapter := range s.Adapter {
		if !filepath.IsLocal(filepath.FromSlash(adapter)) {
			return fmt.Errorf("内核 %s 的 adapter.%s 必须是描述文件目录内的相对路径", s.ID, goos)
		}
	}
	if len(s.Executable) == 0 && s.Fingerprint.Mode != FingerprintDefault {
		return fmt.Errorf("内核 %s 缺少 executable", s.ID)
	}
	for _, prefix := range s.Env {
		// 前缀过短等于放开整个环境，可以改写 PATH、代理等变量。
		if len(prefix) < 4 || !strings.HasSuffix(prefix, "_") {
			return fmt.Errorf("内核 %s 的 env 前缀 %q 无效：至少 4 个字符并以下划线结尾", s.ID, prefix)
		}
	}
	var err error
	if s.Version.dirName, err = compileDirName(s.Version.DirName, true); err != nil {
		return fmt.Errorf("内核 %s 的 version.dirName 无效: %w", s.ID, err)
	}
	if s.Detect.dirName, err = compileDirName(s.Detect.DirName, false); err != nil {
		return fmt.Errorf("内核 %s 的 detect.dirName 无效: %w", s.ID, err)
	}
	if s.Detect.dirName == nil {
		s.Detect.dirName = s.Version.dirName
	}
	if err := s.initFingerprint(); err != nil {
		return err
	}
	for field := range s.Fingerprint.Expect {
		if !expectFields[field] {
			return fmt.Errorf("内核 %s 的 fingerprint.expect 字段 %q 无效", s.ID, field)
		}
	}
	return nil
}

// expectFields 是检测页支持按内核指定期望值的字段。
var expectFields = map[string]bool{
	"language": true, "timezone": true, "deviceMemory": true, "colorDepth": true,
	"touchPoints": true, "webglVendor": true, "webglRenderer": true,
}

func compileDirName(pattern string, needGroup bool) (*regexp.Regexp, error) {
	if strings.TrimSpace(pattern) == "" {
		return nil, nil
	}
	re, err := regexp.Compile("(?i)" + pattern)
	if err != nil {
		return nil, err
	}
	if needGroup && re.NumSubexp() < 1 {
		return nil, fmt.Errorf("需要一个分组来取版本号")
	}
	return re, nil
}

func (s *Spec) initFingerprint() error {
	switch s.Fingerprint.Mode {
	case FingerprintDefault, FingerprintRules, FingerprintNone:
	default:
		return fmt.Errorf("内核 %s 的 fingerprint.mode %q 无效", s.ID, s.Fingerprint.Mode)
	}
	if seed := s.Fingerprint.Seed; seed.Min < 0 || seed.Max < seed.Min {
		return fmt.Errorf("内核 %s 的 fingerprint.seed 区间无效", s.ID)
	}
	s.args = make(map[string]ArgRule, len(s.Fingerprint.Args))
	for index, rule := range s.Fingerprint.Args {
		rule.Name = strings.ToLower(strings.TrimSpace(rule.Name))
		if rule.Action == "" {
			rule.Action = ArgKeep
		}
		if ArgKey(rule.Name) != rule.Name || strings.Contains(rule.Name, "=") {
			return fmt.Errorf("内核 %s 的参数规则 %q 无效：name 应为 --xxx", s.ID, rule.Name)
		}
		switch rule.Action {
		case ArgKeep, ArgDrop, ArgIgnored:
			if rule.To != "" {
				return fmt.Errorf("内核 %s 的参数规则 %s 只有 rename 才能写 to", s.ID, rule.Name)
			}
		case ArgRename:
			if ArgKey(rule.To) == "" || ArgKey(rule.To) == rule.Name {
				return fmt.Errorf("内核 %s 的参数规则 %s 缺少有效的 to", s.ID, rule.Name)
			}
		default:
			return fmt.Errorf("内核 %s 的参数规则 %s 的 action %q 无效", s.ID, rule.Name, rule.Action)
		}
		if _, exists := s.args[rule.Name]; exists {
			return fmt.Errorf("内核 %s 的参数规则 %s 重复", s.ID, rule.Name)
		}
		s.args[rule.Name] = rule
		s.Fingerprint.Args[index] = rule
	}
	// 改名后的参数不能再命中改名或丢弃规则，否则同一条命令行处理两次结果不同。
	for _, rule := range s.args {
		if rule.Action != ArgRename {
			continue
		}
		if next, ok := s.args[ArgKey(rule.To)]; ok && (next.Action == ArgRename || next.Action == ArgDrop) {
			return fmt.Errorf("内核 %s 的参数规则 %s 改名后又命中了 %s 规则", s.ID, rule.Name, next.Name)
		}
	}
	return nil
}

// IsDefault 表示该内核沿用原有逻辑，不按描述文件处理。
func (s *Spec) IsDefault() bool { return s.Fingerprint.Mode == FingerprintDefault }

// Candidates 返回当前平台的可执行文件候选名。
func (s *Spec) Candidates() []string {
	if s == nil {
		return nil
	}
	return s.Executable[goruntime.GOOS]
}

// Rule 返回描述文件里写明的规则。
func (s *Spec) Rule(key string) (ArgRule, bool) {
	rule, ok := s.args[strings.ToLower(strings.TrimSpace(key))]
	return rule, ok
}
