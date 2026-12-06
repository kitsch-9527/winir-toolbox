package filesystem

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.starlark.net/starlark"
)

// FilesystemFind 是 filesystem_find builtin：root? 必填, pattern 必填。
// filepath.Walk 收集匹配文件路径，join "\n" 返回 string。
// 错误统一前缀 filesystem_find:。
func FilesystemFind(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var root string
	var pattern string
	if err := starlark.UnpackArgs("filesystem_find", args, kwargs,
		"root", &root, "pattern", &pattern); err != nil {
		return nil, err
	}

	// 先校验 pattern：非法模式不能变成“没有匹配”。
	if _, err := filepath.Match(pattern, ""); err != nil {
		return nil, fmt.Errorf("filesystem_find: invalid pattern %q: %w", pattern, err)
	}

	var results []string
	walkErr := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			if path == root {
				return err // 根不可读：明确失败，结果空不代表没有匹配
			}
			return nil // 子项不可读：跳过，继续遍历
		}
		if info.IsDir() {
			return nil
		}
		if match, _ := filepath.Match(pattern, info.Name()); match {
			results = append(results, path)
		}
		return nil
	})
	if walkErr != nil {
		return nil, fmt.Errorf("filesystem_find: %w", walkErr)
	}

	return starlark.String(strings.Join(results, "\n")), nil
}
