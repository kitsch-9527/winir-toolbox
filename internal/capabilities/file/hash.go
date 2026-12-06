package file

import (
	"fmt"

	"github.com/kitsch-9527/winir-toolbox/internal/kernel/fs"
	"go.starlark.net/starlark"
)

// FileHash 是 file_hash builtin：path 必填；algo 缺省 "sha1"
// （旧 CommandSpec 缺省），可选 md5/sha1/sha256。返回 hex 字符串。
// 错误统一前缀 file_hash:。
func FileHash(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var path string
	var algoV starlark.Value
	if err := starlark.UnpackArgs("file_hash", args, kwargs,
		"path", &path,
		"algo?", &algoV); err != nil {
		return nil, err
	}
	algo := "sha1"
	if algoV != nil {
		s, ok := starlark.AsString(algoV)
		if !ok {
			return nil, fmt.Errorf("file_hash: algo must be a string")
		}
		algo = s
	}

	hash, err := fs.FileHash(path, algo)
	if err != nil {
		return nil, fmt.Errorf("file_hash: %w", err)
	}
	return starlark.String(hash), nil
}
