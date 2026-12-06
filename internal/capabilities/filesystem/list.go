// Package filesystem 提供文件系统能力层的纯 builtin 实现（v3：签名即契约）。
// 由 internal/capabilities 显式注册为 predeclared（filesystem_list 等），
// 不再走 Collector/CommandSpec 声明机制。错误统一前缀 filesystem_*:。
package filesystem

import (
	"github.com/kitsch-9527/winir-toolbox/internal/kernel/fs"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// FilesystemList 是 filesystem_list builtin：path 必填, calc_size?=false。
// 返回目录条目 list[dict{name,path,size,size_human,is_dir,mod_time,permissions,owner}]。
// 错误统一前缀 filesystem_list:。
func FilesystemList(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var path string
	var calcSize bool
	if err := starlark.UnpackArgs("filesystem_list", args, kwargs,
		"path", &path, "calc_size?", &calcSize); err != nil {
		return nil, err
	}

	entries, err := fs.ListDir(path, calcSize)
	return starlarkrt.MarshalResult("filesystem_list", entries, err)
}
