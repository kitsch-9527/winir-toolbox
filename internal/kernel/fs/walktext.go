package fs

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
)

// WalkOpts 控制 WalkText 的遍历行为。
type WalkOpts struct {
	Depth      int  // 递归深度，0=不限制
	MaxEntries int  // 每层最大条目数，0=不限制
	DirOnly    bool // 只显示目录
	NoInfo     bool // 跳过 stat（只输出文件名）
	All        bool // 包含隐藏/系统文件
}

// WalkText 以 tree /f 风格将目录结构流式写入 w。不建内存树。
func WalkText(w io.Writer, root string, opts WalkOpts) error {
	info, err := os.Stat(root)
	if err != nil {
		return fmt.Errorf("walk root: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("walk root: %q is not a directory", root)
	}

	name := filepath.Base(root)
	fmt.Fprintln(w, name)
	return walkDir(w, root, "", opts, 1)
}

// walkDir 递归遍历目录。indent 是父级前缀，depth 从 1 开始。
func walkDir(w io.Writer, path, indent string, opts WalkOpts, depth int) error {
	entries, err := os.ReadDir(path)
	if err != nil {
		fmt.Fprintf(w, "%s%s [error: %v]\n", indent, filepath.Base(path), err)
		return nil
	}

	// Filter and sort
	entries = filterEntries(entries, opts)
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	// Cap at MaxEntries
	if opts.MaxEntries > 0 && len(entries) > opts.MaxEntries {
		entries = entries[:opts.MaxEntries]
	}

	for i, entry := range entries {
		isLast := i == len(entries)-1
		prefix := "├── "
		connector := "│   "
		if isLast {
			prefix = "└── "
			connector = "    "
		}

		name := entry.Name()
		if entry.IsDir() {
			fmt.Fprintf(w, "%s%s%s\n", indent, prefix, name)
			if opts.Depth <= 0 || depth < opts.Depth {
				walkDir(w, filepath.Join(path, name), indent+connector, opts, depth+1)
			}
		} else if !opts.DirOnly {
			fmt.Fprintf(w, "%s%s%s\n", indent, prefix, name)
		}
	}

	return nil
}

// filterEntries 按 WalkOpts 过滤目录条目。
func filterEntries(entries []os.DirEntry, opts WalkOpts) []os.DirEntry {
	result := make([]os.DirEntry, 0, len(entries))
	for _, e := range entries {
		if !opts.All && isHidden(e.Name()) {
			continue
		}
		if !opts.All && e.Name()[0] == '.' {
			continue
		}
		result = append(result, e)
	}
	return result
}

// isHidden 粗略检查文件名是否以 . 开头（类 Unix 隐藏）。
func isHidden(name string) bool {
	return len(name) > 0 && name[0] == '.'
}
