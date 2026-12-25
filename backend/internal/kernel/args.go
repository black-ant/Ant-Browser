package kernel

import (
	"fmt"
	"strings"
)

// ArgKey 返回启动参数的小写键名，不是 --xxx 形式时返回空串。
func ArgKey(arg string) string {
	arg = strings.TrimSpace(arg)
	if !strings.HasPrefix(arg, "--") || len(arg) == 2 {
		return ""
	}
	key, _, _ := strings.Cut(arg, "=")
	return strings.ToLower(strings.TrimSpace(key))
}

func argValue(arg string) string {
	_, value, _ := strings.Cut(arg, "=")
	return strings.TrimSpace(value)
}

// fingerprintArgPrefixes 覆盖所有只有改指纹的内核才认识的参数。
var fingerprintArgPrefixes = []string{"--fingerprint", "--disable-spoofing", "--disable-gpu-fingerprint"}

// IsFingerprintArg 表示该参数只对能改指纹的内核有意义。
func IsFingerprintArg(key string) bool {
	for _, prefix := range fingerprintArgPrefixes {
		if strings.HasPrefix(key, prefix) {
			return true
		}
	}
	return false
}

// EffectiveRule 返回实际生效的规则。没有写明规则的参数默认原样下发；不能改指纹的内核则不下发指纹参数。
func (s *Spec) EffectiveRule(key string) ArgRule {
	if rule, ok := s.args[key]; ok {
		return rule
	}
	if s.Fingerprint.Mode == FingerprintNone && IsFingerprintArg(key) {
		return ArgRule{Name: key, Action: ArgDrop}
	}
	return ArgRule{Name: key, Action: ArgKeep}
}

// apply 返回参数在本内核上的写法，不下发时返回空串。
func (r ArgRule) apply(arg string) string {
	switch r.Action {
	case ArgDrop:
		return ""
	case ArgRename:
		if strings.Contains(r.To, "=") {
			return r.To
		}
		if _, value, ok := strings.Cut(arg, "="); ok {
			return r.To + "=" + value
		}
		return r.To
	default:
		return arg
	}
}

// AdaptArgs 把通用启动参数转换成本内核的写法。对已经转换过的参数再执行一次结果不变。
// 不是 --xxx 形式的内容（例如启动网址）保持不动。
func (s *Spec) AdaptArgs(args []string) []string {
	if s.IsDefault() {
		return args
	}
	explicit := make(map[string]bool, len(args))
	for _, arg := range args {
		explicit[ArgKey(arg)] = true
	}
	adapted := make([]string, 0, len(args))
	for _, arg := range args {
		key := ArgKey(arg)
		if key == "" {
			adapted = append(adapted, arg)
			continue
		}
		rule := s.EffectiveRule(key)
		// 用户已经按本内核的写法写过这个参数，以用户写的为准。
		if rule.Action == ArgRename && explicit[ArgKey(rule.To)] {
			continue
		}
		if value := rule.apply(arg); value != "" {
			adapted = append(adapted, value)
		}
	}
	return adapted
}

// DefaultArgs 从全局默认指纹参数里去掉本内核不支持的，用作新实例的初值。
func (s *Spec) DefaultArgs(args []string) []string {
	if s.IsDefault() {
		return append([]string{}, args...)
	}
	kept := make([]string, 0, len(args))
	for _, arg := range args {
		if key := ArgKey(arg); key == "" || s.EffectiveRule(key).Supported() {
			kept = append(kept, arg)
		}
	}
	return kept
}

// PlanRow 是指纹能力矩阵的一行。Status 沿用界面已有的取值，新增内核不用改界面。
type PlanRow struct {
	Capability string
	Status     string
	InputArg   string
	RuntimeArg string
	Action     string
	Note       string
}

// Plan 是一组指纹参数在本内核上的处理结果。
type Plan struct {
	Args     []string
	Rows     []PlanRow
	Warnings []string
}

const seedArg = "--fingerprint"

// PlanFingerprint 计算实际下发的指纹参数，并逐条说明原因。
// baseSeed 由调用方按实例 ID 生成；hasProfile 为 false 表示实例还没保存，种子留到启动时补。
func (s *Spec) PlanFingerprint(args []string, version string, baseSeed int, hasProfile bool) Plan {
	plan := Plan{}
	if strings.TrimSpace(version) == "" {
		plan.Warnings = append(plan.Warnings, fmt.Sprintf("未识别 %s 内核版本，无法确认个别参数是否适用", s.Name))
	}
	if s.Fingerprint.Mode == FingerprintNone {
		plan.Warnings = append(plan.Warnings, fmt.Sprintf("%s 不能修改浏览器指纹，网站看到的是本机真实指纹", s.Name))
	}

	hasSeed := false
	for _, arg := range args {
		hasSeed = hasSeed || ArgKey(arg) == seedArg
	}
	if !hasSeed && s.EffectiveRule(seedArg).Supported() {
		if hasProfile {
			seed := fmt.Sprintf("%s=%d", seedArg, s.Fingerprint.Seed.fit(baseSeed))
			plan.Args = append(plan.Args, seed)
			plan.Rows = append(plan.Rows, PlanRow{"指纹种子", "injected", "", seed, "后端补齐", "配置未设置种子，按实例 ID 生成固定种子" + s.Fingerprint.Seed.note()})
		} else {
			plan.Rows = append(plan.Rows, PlanRow{"指纹种子", "pending", "", "", "启动时补齐", "创建态没有实例 ID，保存后启动会生成稳定种子"})
		}
	}

	unsupported := false
	for _, arg := range args {
		arg = strings.TrimSpace(arg)
		if arg == "" {
			continue
		}
		key := ArgKey(arg)
		if key == "" {
			plan.Args = append(plan.Args, arg)
			continue
		}
		row := s.planRow(key, arg)
		if row.RuntimeArg != "" {
			plan.Args = append(plan.Args, row.RuntimeArg)
		}
		unsupported = unsupported || !s.EffectiveRule(key).Supported()
		plan.Rows = append(plan.Rows, row)
	}
	plan.Args = s.AdaptArgs(plan.Args)
	if unsupported && s.Fingerprint.Mode != FingerprintNone {
		plan.Warnings = append(plan.Warnings, fmt.Sprintf("有些参数在 %s 内核下不生效，建议按提示替换", s.Name))
	}
	return plan
}

func (s *Spec) planRow(key, arg string) PlanRow {
	rule := s.EffectiveRule(key)
	_, known := s.args[key]
	row := PlanRow{Capability: rule.Label, InputArg: arg, RuntimeArg: rule.apply(arg), Note: rule.Hint}
	if row.Capability == "" {
		row.Capability = key
	}
	switch rule.Action {
	case ArgRename:
		row.Status, row.Action = "converted", "改用内核对应的参数"
	case ArgDrop, ArgIgnored:
		row.Status, row.Action = "removed", "不下发"
		if rule.Action == ArgIgnored {
			row.Status, row.Action = "not_effective", "原样传递"
		}
		row.Note = fmt.Sprintf("%s 没有这个参数，不会生效", s.Name)
		if rule.Hint != "" {
			row.Note += "。" + rule.Hint
		}
	default:
		row.Status, row.Action = "kept", "保留"
		if !known {
			row.Status = "kept_unknown"
			row.Note = "描述文件没有收录该参数，按原样传递"
		} else if row.Note == "" {
			row.Note = fmt.Sprintf("%s 支持的参数", s.Name)
		}
		if key == seedArg && strings.EqualFold(argValue(arg), "off") {
			row.Note = "--fingerprint=off 会暴露真实指纹，请勿用于正式实例"
		}
	}
	return row
}

func (r SeedRule) fit(seed int) int {
	if r.Max == 0 {
		return seed
	}
	return r.Min + seed%(r.Max-r.Min+1)
}

func (r SeedRule) note() string {
	if r.Max == 0 {
		return ""
	}
	return fmt.Sprintf("（取值范围 %d-%d）", r.Min, r.Max)
}

// ExpectedValue 返回检测页某个字段的期望值，描述文件没有定义该字段时 ok 为 false。
func (s *Spec) ExpectedValue(field string, args []string) (value string, ok bool) {
	keys, ok := s.Fingerprint.Expect[field]
	if !ok {
		return "", false
	}
	for _, key := range keys {
		for index := len(args) - 1; index >= 0; index-- {
			if ArgKey(args[index]) == key {
				if value := argValue(args[index]); value != "" {
					return value, true
				}
			}
		}
	}
	return "", true
}
