package filesystem

import (
	"bytes"
	"fmt"

	"github.com/kitsch-9527/winir-toolbox/internal/kernel/fs"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// FilesystemTree 是 filesystem_tree builtin：path 必填,
// depth?=0, max?=0, dir?=false, all?=false, format?="json"。
// format=text → 流式文本 string（WalkText）；否则内存树 dict（Tree，读错误吞掉——
// 行为与旧 tree.go 一致）。错误统一前缀 filesystem_tree:。
func FilesystemTree(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var path string
	var depth int64
	var max int64
	var dirOnly bool
	var all bool
	var format string
	if err := starlark.UnpackArgs("filesystem_tree", args, kwargs,
		"path", &path,
		"depth?", &depth, "max?", &max,
		"dir?", &dirOnly, "all?", &all, "format?", &format); err != nil {
		return nil, err
	}
	if format == "" {
		format = "json"
	}

	if format == "text" {
		// 流式文本路径：不建内存树，直接遍历写入 buffer
		var buf bytes.Buffer
		if err := fs.WalkText(&buf, path, fs.WalkOpts{
			Depth:      int(depth),
			MaxEntries: int(max),
			DirOnly:    dirOnly,
			All:        all,
		}); err != nil {
			return nil, fmt.Errorf("filesystem_tree: %w", err)
		}
		return starlark.String(buf.String()), nil
	}

	// JSON 路径：构建完整内存树
	root := fs.Tree(path, fs.TreeType{
		All:   all,
		Dir:   dirOnly,
		Depth: int(depth),
	})
	return starlarkrt.MarshalValue(root), nil
}
