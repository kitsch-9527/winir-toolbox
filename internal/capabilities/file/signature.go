package file

import (
	sec "github.com/kitsch-9527/wcorefx/security"
	"github.com/kitsch-9527/winir-toolbox/internal/kernel/fileinfo"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// FileSignature 是 file_signature builtin：path 必填，返回 dict
// （fileSignatureRow：路径 + 首个签名摘要 + 完整签名列表）。
// 未签名或签名无效不视为错误（与 process.signature 语义一致）；文件不可达
// 时返回一行 Err 字段而非中断。错误统一前缀 file_signature:。
func FileSignature(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var path string
	if err := starlark.UnpackArgs("file_signature", args, kwargs, "path", &path); err != nil {
		return nil, err
	}

	row := fileSignatureRow{Path: path}

	sig, err := sec.VerifySignature(path)
	if err != nil {
		row.Err = err.Error()
		return starlarkrt.MarshalValue(row), nil
	}
	if len(sig.Signers) > 0 {
		row.Signer = sig.Signers[0].SubjectCommonName
		row.IsValid = sig.Signers[0].Valid
	}
	if !sig.SigningTime.IsZero() {
		row.TimeStamp = sig.SigningTime.Format("2006-01-02 15:04:05")
	}
	row.Signature = fileinfo.FileSignatureInfo{
		Signatures:  signatureEntries(sig),
		SigningTime: row.TimeStamp,
	}

	return starlarkrt.MarshalValue(row), nil
}
