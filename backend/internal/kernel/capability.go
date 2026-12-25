package kernel

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Capability 是主程序会用到、但不是每种内核都具备的能力。
type Capability string

const (
	CapControl       Capability = "control"        // 能通过调试端口接管
	CapTabs          Capability = "tabs"           // 能新建、列出、关闭标签页
	CapEvaluate      Capability = "evaluate"       // 能执行页面脚本
	CapCookies       Capability = "cookies"        // 能读写 Cookie
	CapExtensions    Capability = "extensions"     // 能在运行中加载插件，静默启动也依赖它
	CapExtensionFlag Capability = "extension-flag" // 能用启动参数加载插件
	CapPackExtension Capability = "pack-extension" // 能打包插件
	CapSeed          Capability = "seed"           // 指纹种子生效
	CapClose         Capability = "close"          // 能正常关闭
)

// capabilityCatalog 列出全部能力，顺序就是界面和日志里的显示顺序。
var capabilityCatalog = []struct {
	id    Capability
	label string
}{
	{CapControl, "远程接管"},
	{CapTabs, "标签页"},
	{CapEvaluate, "页面脚本"},
	{CapCookies, "Cookie"},
	{CapExtensions, "运行中加载插件"},
	{CapExtensionFlag, "启动时加载插件"},
	{CapPackExtension, "打包插件"},
	{CapSeed, "指纹种子"},
	{CapClose, "正常关闭"},
}

type Status string

const (
	StatusUntested    Status = "untested"
	StatusSupported   Status = "supported"
	StatusUnsupported Status = "unsupported"
	// StatusFailed 表示检测没有得出结论（例如浏览器没启动起来），不能当成不支持。
	StatusFailed Status = "failed"
)

type Result struct {
	Status Status `json:"status"`
	Detail string `json:"detail,omitempty"`
}

// Report 是某个内核版本的检测结果。
type Report struct {
	Kernel  string `json:"kernel"`
	Version string `json:"version"`
	// Browser 是浏览器自己报告的版本，例如 Chrome/151.0.7922.108。
	Browser   string                `json:"browser,omitempty"`
	CheckedAt time.Time             `json:"checkedAt"`
	Results   map[Capability]Result `json:"results"`
}

// Store 按“内核 + 版本”保存能力。同一版本装在不同目录里共用一份结果。
type Store struct {
	mu      sync.Mutex
	path    string
	reports map[string]Report
}

// OpenStore 读取能力记录。文件损坏时从空记录开始并返回错误：它只是缓存，不能影响程序启动。
func OpenStore(path string) (*Store, error) {
	store := &Store{path: path, reports: map[string]Report{}}
	if path == "" {
		return store, nil
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return store, nil
	}
	if err != nil {
		return store, fmt.Errorf("读取内核能力记录失败: %w", err)
	}
	if err := json.Unmarshal(data, &store.reports); err != nil {
		store.reports = map[string]Report{}
		return store, fmt.Errorf("内核能力记录已损坏，将重新检测: %w", err)
	}
	return store, nil
}

func storeKey(kernelID, version string) string {
	return normalizeID(kernelID) + "@" + strings.TrimSpace(version)
}

// Report 返回已有的检测结果。
func (s *Store) Report(kernelID, version string) (Report, bool) {
	if s == nil {
		return Report{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	report, ok := s.reports[storeKey(kernelID, version)]
	if ok {
		report.Results = cloneResults(report.Results)
	}
	return report, ok
}

// Status 返回某项能力的状态，没有记录时是 untested。
func (s *Store) Status(kernelID, version string, capability Capability) Status {
	report, ok := s.Report(kernelID, version)
	if !ok {
		return StatusUntested
	}
	if result, ok := report.Results[capability]; ok {
		return result.Status
	}
	return StatusUntested
}

// Unsupported 表示已经确认不支持。没检测过或检测失败都返回 false，仍然让功能去尝试。
func (s *Store) Unsupported(kernelID, version string, capability Capability) bool {
	return s.Status(kernelID, version, capability) == StatusUnsupported
}

// Save 用一次完整检测的结果替换旧记录。
func (s *Store) Save(report Report) error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	report.Results = cloneResults(report.Results)
	s.reports[storeKey(report.Kernel, report.Version)] = report
	return s.flush()
}

// Observe 记录实际使用中得到的结论，下次不必再失败一次。版本未知时不记录，避免升级后仍被旧结论挡住。
func (s *Store) Observe(kernelID, version string, capability Capability, result Result) error {
	if s == nil || strings.TrimSpace(version) == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	key := storeKey(kernelID, version)
	report, ok := s.reports[key]
	if !ok {
		report = Report{Kernel: normalizeID(kernelID), Version: strings.TrimSpace(version)}
	}
	if report.Results[capability] == result {
		return nil
	}
	report.Results = cloneResults(report.Results)
	report.Results[capability] = result
	s.reports[key] = report
	return s.flush()
}

func cloneResults(results map[Capability]Result) map[Capability]Result {
	cloned := make(map[Capability]Result, len(results)+1)
	for capability, result := range results {
		cloned[capability] = result
	}
	return cloned
}

func (s *Store) flush() error {
	if s.path == "" {
		return nil
	}
	data, err := json.MarshalIndent(s.reports, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("保存内核能力记录失败: %w", err)
	}
	temp := s.path + ".tmp"
	if err := os.WriteFile(temp, data, 0o644); err != nil {
		return fmt.Errorf("保存内核能力记录失败: %w", err)
	}
	if err := os.Rename(temp, s.path); err != nil {
		_ = os.Remove(temp)
		return fmt.Errorf("保存内核能力记录失败: %w", err)
	}
	return nil
}

// Summary 按固定顺序返回结果，供界面和日志使用。
func (r Report) Summary() []CapabilityResult {
	rows := make([]CapabilityResult, 0, len(capabilityCatalog))
	for _, item := range capabilityCatalog {
		result, ok := r.Results[item.id]
		if !ok {
			result = Result{Status: StatusUntested}
		}
		rows = append(rows, CapabilityResult{item.id, item.label, result.Status, result.Detail})
	}
	return rows
}

type CapabilityResult struct {
	ID     Capability
	Label  string
	Status Status
	Detail string
}

// UnsupportedLabels 返回确认不支持的能力名称。
func (r Report) UnsupportedLabels() []string {
	var labels []string
	for _, row := range r.Summary() {
		if row.Status == StatusUnsupported {
			labels = append(labels, row.Label)
		}
	}
	sort.Strings(labels)
	return labels
}
