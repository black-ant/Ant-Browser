package kernel

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

const (
	// FingerprintChromium 是默认内核：没有写明内核类型的旧数据都按它处理。
	FingerprintChromium = "fingerprint_chromium"

	specFileName = "kernel.json"
)

//go:embed builtin
var builtinFS embed.FS

// builtinOrder 决定界面上的顺序，也是目录识别的优先顺序。
var builtinOrder = []string{FingerprintChromium, "cloak", "clearcote", "chromium"}

// Registry 保存所有已知内核。
type Registry struct {
	mu      sync.RWMutex
	order   []string
	specs   map[string]*Spec
	aliases map[string]string
}

// NewRegistry 返回只含内置内核的注册表。内置描述文件有错属于编译期问题，直接 panic。
func NewRegistry() *Registry {
	r := &Registry{specs: map[string]*Spec{}, aliases: map[string]string{}}
	for _, id := range builtinOrder {
		data, err := builtinFS.ReadFile(path.Join("builtin", id, specFileName))
		if err != nil {
			panic(fmt.Sprintf("读取内置内核 %s 失败: %v", id, err))
		}
		spec, err := Parse(data)
		if err != nil {
			panic(fmt.Sprintf("内置内核 %s 无效: %v", id, err))
		}
		if spec.ID != id {
			panic(fmt.Sprintf("内置内核目录 %s 与 id %s 不一致", id, spec.ID))
		}
		spec.Builtin = true
		if err := r.add(spec); err != nil {
			panic(err.Error())
		}
	}
	return r
}

func (r *Registry) add(spec *Spec) error {
	names := append([]string{spec.ID}, spec.Aliases...)
	for _, name := range names {
		key := normalizeID(name)
		if owner, exists := r.aliases[key]; exists {
			return fmt.Errorf("内核 %s 的名字 %s 已被 %s 占用", spec.ID, name, owner)
		}
	}
	for _, name := range names {
		r.aliases[normalizeID(name)] = spec.ID
	}
	r.specs[spec.ID] = spec
	r.order = append(r.order, spec.ID)
	return nil
}

// LoadDir 加载用户目录下的内核：<dir>/<任意目录名>/kernel.json。
// 目录不存在不算错误；单个内核有问题时跳过它并返回错误，不影响其他内核。
func (r *Registry) LoadDir(dir string) []error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return []error{fmt.Errorf("读取内核目录 %s 失败: %w", dir, err)}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.removeUserSpecs()
	var errs []error
	for _, entry := range entries {
		specDir := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(filepath.Join(specDir, specFileName))
		if err != nil {
			if !os.IsNotExist(err) && !isNotDir(err) {
				errs = append(errs, fmt.Errorf("读取内核 %s 失败: %w", entry.Name(), err))
			}
			continue
		}
		spec, err := Parse(data)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", filepath.Join(entry.Name(), specFileName), err))
			continue
		}
		if spec.Dir, err = filepath.Abs(specDir); err != nil {
			errs = append(errs, err)
			continue
		}
		if err := r.add(spec); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}

func (r *Registry) removeUserSpecs() {
	order := r.order[:0]
	for _, id := range r.order {
		if r.specs[id].Builtin {
			order = append(order, id)
			continue
		}
		delete(r.specs, id)
		for alias, owner := range r.aliases {
			if owner == id {
				delete(r.aliases, alias)
			}
		}
	}
	r.order = order
}

func isNotDir(err error) bool {
	pathErr, ok := err.(*fs.PathError)
	return ok && strings.Contains(pathErr.Err.Error(), "not a directory")
}

func normalizeID(id string) string { return strings.ToLower(strings.TrimSpace(id)) }

// Normalize 把别名转成标准 id，空值视为 fingerprint-chromium。
// 不认识的 id 原样保留：描述文件暂时缺失时不能把用户的内核悄悄改成另一种。
func (r *Registry) Normalize(id string) string {
	key := normalizeID(id)
	if key == "" {
		return FingerprintChromium
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	if canonical, ok := r.aliases[key]; ok {
		return canonical
	}
	return key
}

// Get 返回内核描述，不认识时返回 false。
func (r *Registry) Get(id string) (*Spec, bool) {
	id = r.Normalize(id)
	r.mu.RLock()
	defer r.mu.RUnlock()
	spec, ok := r.specs[id]
	return spec, ok
}

// List 按展示顺序返回全部内核。
func (r *Registry) List() []*Spec {
	r.mu.RLock()
	defer r.mu.RUnlock()
	specs := make([]*Spec, 0, len(r.order))
	for _, id := range r.order {
		specs = append(specs, r.specs[id])
	}
	return specs
}

// Detect 根据目录名推断内核类型，认不出时返回 false，由调用方按默认内核处理。
// 目录自己的名字认不出时再看子目录名，例如 Cloak 的缓存目录里是 chromium-<版本>。
func (r *Registry) Detect(dir string) (*Spec, bool) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return nil, false
	}
	specs := r.List()
	match := func(name string) (*Spec, bool) {
		for _, spec := range specs {
			if spec.Detect.dirName != nil && spec.Detect.dirName.MatchString(name) {
				return spec, true
			}
		}
		return nil, false
	}
	if spec, ok := match(filepath.Base(filepath.Clean(dir))); ok {
		return spec, true
	}
	for _, name := range childDirNames(dir) {
		spec, ok := match(name)
		if !ok {
			continue
		}
		// 程序就在这一层时，子目录只是恰好放在里面的另一个内核，不能代表它。
		if _, _, direct := findShallow(dir, spec.Candidates()); direct {
			continue
		}
		return spec, true
	}
	return nil, false
}

func childDirNames(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	return names
}

var defaultRegistry = sync.OnceValue(NewRegistry)

// Default 返回进程内共用的注册表。
func Default() *Registry { return defaultRegistry() }
