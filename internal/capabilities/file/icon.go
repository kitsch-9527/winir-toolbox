package file

import (
	"fmt"

	pefile "github.com/kitsch-9527/wcorefx/pefile"
	"go.starlark.net/starlark"
)

// FileIcon 是 file_icon builtin：path 必填，返回 PE 图标 .ico 原始字节（bytes 类型）。
// 纯提取（不写盘）——Rust icon_bytes(path) -> Vec<u8> 直译；写盘由 star 侧
// file.write_bytes 组合（@lib:enrich write_icons）。错误统一前缀 file_icon:。
func FileIcon(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var path string
	if err := starlark.UnpackArgs("file_icon", args, kwargs, "path", &path); err != nil {
		return nil, err
	}

	data, err := pefile.ExtractIconBytes(path)
	if err != nil {
		return nil, fmt.Errorf("file_icon: %w", err)
	}
	if data == nil {
		// 无图标 / 非 PE：返回空 bytes（非错误），与 extractAndWriteIcon 的空返回语义一致
		return starlark.Bytes(""), nil
	}
	return starlark.Bytes(data), nil
}
