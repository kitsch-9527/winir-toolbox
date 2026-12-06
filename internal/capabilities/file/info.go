package file

import (
	"github.com/kitsch-9527/winir-toolbox/internal/kernel/fileinfo"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// FileInfo 是 file_info builtin：path 必填，返回单元素 list[dict]
// （内嵌 FileInfo 字段 + @sha1）。文件不存在或无法访问 — 仍返回一行带
// exists=false（与旧 Collect 语义一致，非错误）。错误统一前缀 file_info:。
// 可选 keyword 参数 sha1/signature（默认 false）：贵计算显式 opt-in——
// sha1=false → SHA1/@sha1 不算；signature=false → 签名校验跳过。
// exists/version/company/description/size/时间戳 恒算。
func FileInfo(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var path string
	var sha1 bool
	var signature bool
	if err := starlark.UnpackArgs("file_info", args, kwargs,
		"path", &path, "sha1?", &sha1, "signature?", &signature); err != nil {
		return nil, err
	}
	meta, sha1Short, err := fileinfo.Get(path, fileinfo.Options{
		SHA1:      sha1,
		Signature: signature,
	})
	if err != nil {
		return starlarkrt.MarshalValue([]fileInfoRow{{
			FileInfo: fileinfo.FileInfo{ImageExists: false, Path: path},
		}}), nil
	}
	return starlarkrt.MarshalValue([]fileInfoRow{{
		FileInfo:  meta,
		SHA1Short: sha1Short,
	}}), nil
}
