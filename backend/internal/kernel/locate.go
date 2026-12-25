package kernel

import (
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// maxSearchDepth 是在内核目录里向下查找可执行文件的最大层数，足够覆盖压缩包多套一层目录的情况。
const maxSearchDepth = 5

// FindExecutable 在内核目录里查找当前平台的可执行文件，返回路径和命中的候选名。
// 目录里有多个版本时只用版本最高的那个，保证启动的程序和显示的版本号来自同一处。
func (s *Spec) FindExecutable(dir string) (string, string, bool) {
	candidates := s.Candidates()
	if strings.TrimSpace(dir) == "" || len(candidates) == 0 {
		return "", "", false
	}
	if versionDir, _, ok := s.versionDir(dir); ok {
		if path, candidate, found := findShallow(versionDir, candidates); found {
			return path, candidate, true
		}
	}
	if path, candidate, ok := findShallow(dir, candidates); ok {
		return path, candidate, true
	}
	return findNested(dir, candidates)
}

func findShallow(dir string, candidates []string) (string, string, bool) {
	info, err := os.Stat(dir)
	if err != nil {
		return "", "", false
	}
	base := filepath.Base(dir)
	for _, candidate := range candidates {
		if !info.IsDir() {
			// 用户直接填了可执行文件的路径。
			if strings.EqualFold(base, filepath.Base(filepath.FromSlash(candidate))) {
				return dir, candidate, true
			}
			continue
		}
		relative := filepath.FromSlash(candidate)
		// 用户填的是 macOS 的 .app 目录，候选名里的第一段就是它自己。
		if bundle, rest, ok := strings.Cut(candidate, "/"); ok && strings.HasSuffix(strings.ToLower(bundle), ".app") && strings.EqualFold(bundle, base) {
			relative = filepath.FromSlash(rest)
		}
		path := filepath.Join(dir, relative)
		if file, err := os.Stat(path); err == nil && !file.IsDir() {
			return path, candidate, true
		}
	}
	return "", "", false
}

func findNested(dir string, candidates []string) (string, string, bool) {
	byName := make(map[string]string, len(candidates))
	for _, candidate := range candidates {
		byName[strings.ToLower(filepath.Base(filepath.FromSlash(candidate)))] = candidate
	}
	var foundPath, foundCandidate string
	_ = filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			if entry != nil && entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			relative, relErr := filepath.Rel(dir, path)
			if relErr == nil && strings.Count(relative, string(filepath.Separator)) >= maxSearchDepth {
				return filepath.SkipDir
			}
			return nil
		}
		if candidate, ok := byName[strings.ToLower(entry.Name())]; ok {
			foundPath, foundCandidate = path, candidate
			return filepath.SkipAll
		}
		return nil
	})
	return foundPath, foundCandidate, foundPath != ""
}

// versionDir 返回应当使用的版本目录：目录自身的名字带版本号就是它自己，否则取版本最高的子目录。
func (s *Spec) versionDir(dir string) (string, string, bool) {
	if s == nil || s.Version.dirName == nil {
		return "", "", false
	}
	if version := s.versionFromName(filepath.Base(filepath.Clean(dir))); version != "" {
		return dir, version, true
	}
	bestDir, bestVersion := "", ""
	for _, name := range childDirNames(dir) {
		version := s.versionFromName(name)
		// 子目录已按名字排序，同版本号时保留先遇到的，结果稳定。
		if version != "" && (bestVersion == "" || CompareVersions(version, bestVersion) > 0) {
			bestDir, bestVersion = filepath.Join(dir, name), version
		}
	}
	return bestDir, bestVersion, bestVersion != ""
}

func (s *Spec) versionFromName(name string) string {
	match := s.Version.dirName.FindStringSubmatch(strings.TrimSpace(name))
	if len(match) < 2 {
		return ""
	}
	return match[1]
}

// CompareVersions 按数值逐段比较点分版本号，返回 -1、0 或 1。
func CompareVersions(left, right string) int {
	a, b := strings.Split(left, "."), strings.Split(right, ".")
	for i := 0; i < max(len(a), len(b)); i++ {
		if x, y := versionSegment(a, i), versionSegment(b, i); x != y {
			if x > y {
				return 1
			}
			return -1
		}
	}
	return 0
}

func versionSegment(parts []string, index int) uint64 {
	if index >= len(parts) {
		return 0
	}
	value, err := strconv.ParseUint(parts[index], 10, 64)
	if err != nil {
		return 0
	}
	return value
}
