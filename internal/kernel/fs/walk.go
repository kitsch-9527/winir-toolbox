package fs

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// FilterSpec 控制 WalkFiltered 的过滤。
type FilterSpec struct {
	Include    []string // glob basename 白名单；nil 缺省 ["*"]；显式空 [] → FILTER_EMPTY 错误
	Exclude    []string // 黑名单，优先级最高；目录命中 → 剪枝（跳 WinSxS/$Recycle.Bin）
	MaxSizeMB  int64    // 0=不限；size ≤ 边界 包含
	MaxAgeDays int64    // 0=不限；modify ≥ now−边界 包含
	Recursive  bool     // 缺省 false：只列 root 直接子文件
}

// ErrFilterEmpty 是 include=[] 的哨兵错误（builtin 层 errors.Is 判别 → FILTER_EMPTY，
// 避免脆弱的错误消息字符串前缀匹配）。
var ErrFilterEmpty = errors.New("FILTER_EMPTY: include filter must not be empty")

// WalkedEntry 是 WalkFiltered 找到的一个文件。
type WalkedEntry struct {
	Path    string
	Size    int64
	ModTime time.Time
}

// WalkFiltered 遍历 root，返回匹配过滤规格的文件。
// 过滤语义：glob 匹配 basename；大小写不敏感；include 只管文件、
// exclude 文件和目录都管（目录命中 → SkipDir 剪枝）；max_size/max_age 边界
// 包含；ModTime.IsZero() 保留；symlink/junction 不跟随（filepath.Walk 的
// Lstat 天然满足）；Recursive=false 只列 root 直接子文件。
func WalkFiltered(root string, f FilterSpec) ([]WalkedEntry, error) {
	if f.Include == nil {
		f.Include = []string{"*"}
	}
	if len(f.Include) == 0 {
		return nil, ErrFilterEmpty
	}

	cutoff := time.Now().AddDate(0, 0, -int(f.MaxAgeDays))

	var entries []WalkedEntry
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		name := info.Name()

		// exclude 文件和目录都管；目录命中 → 剪枝。
		if matchFilter(name, f.Exclude) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if info.IsDir() {
			if !f.Recursive && path != root {
				return filepath.SkipDir
			}
			return nil
		}

		// 仅文件：include 白名单 + 大小/年龄（边界包含）。
		if !matchFilter(name, f.Include) {
			return nil
		}
		if f.MaxSizeMB > 0 && info.Size() > f.MaxSizeMB*1024*1024 {
			return nil
		}
		if f.MaxAgeDays > 0 && !info.ModTime().IsZero() && info.ModTime().Before(cutoff) {
			return nil
		}

		entries = append(entries, WalkedEntry{Path: path, Size: info.Size(), ModTime: info.ModTime()})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return entries, nil
}

// matchFilter 大小写不敏感 glob 匹配（pattern 与 name 都小写后再 Match）。
func matchFilter(name string, patterns []string) bool {
	lower := strings.ToLower(name)
	for _, p := range patterns {
		if ok, err := filepath.Match(strings.ToLower(p), lower); err == nil && ok {
			return true
		}
	}
	return false
}
