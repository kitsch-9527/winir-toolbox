package starlark

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// ProjectRootMarker 是工程根标记文件名。工程根目录（如 samples/）内含此空文件，
// FindProjectRoot 据此从入口目录向上定位工程根。
const ProjectRootMarker = ".collectroot"

// FindProjectRoot 从 startDir 向上查找最近含 ProjectRootMarker 的目录；
// 找不到时返回 startDir 本身（退回「入口目录」语义，向后兼容）。
// startDir 应为绝对路径。
//
// 仅 os.ErrNotExist 视为「无标记，继续向上」；其他 stat 错误（权限/IO 等）无法
// 判定该目录是否含标记，出于健壮性降级退回 startDir（签名仅返回 string，不传播错误）。
func FindProjectRoot(startDir string) string {
	dir := startDir
	for {
		_, err := os.Stat(filepath.Join(dir, ProjectRootMarker))
		if err == nil {
			return dir
		}
		if !errors.Is(err, os.ErrNotExist) {
			return startDir // 非「不存在」的错误：无法判定，退回入口目录
		}
		parent := filepath.Dir(dir)
		if parent == dir { // 到驱动器根了
			return startDir
		}
		dir = parent
	}
}

// ProjectEntry 解析入口文件相对工程根的 canonical 路径。
// 返回工程根（FindProjectRoot 上溯定位；无标记退回入口目录）与以斜杠分隔的
// 工程相对路径（如 "apps/main.star"）。entryPath 可为源码 .star 或字节码 .starc。
func ProjectEntry(entryPath string) (root, rel string, err error) {
	abs, err := filepath.Abs(entryPath)
	if err != nil {
		return "", "", fmt.Errorf("abs entry %q: %w", entryPath, err)
	}
	root = FindProjectRoot(filepath.Dir(abs))
	rel, err = filepath.Rel(root, abs)
	if err != nil {
		return "", "", fmt.Errorf("rel entry %q to project root %q: %w", abs, root, err)
	}
	return root, filepath.ToSlash(rel), nil
}
