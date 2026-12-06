package process

import (
	wcorefxfs "github.com/kitsch-9527/wcorefx/file"
	sec "github.com/kitsch-9527/wcorefx/security"
	coreps "github.com/kitsch-9527/winir-toolbox/internal/process"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// ProcessSignature 是 process_signature builtin：pid 必填，返回
// dict{pid, path, sha1, signer?, is_valid, timestamp?, err?}。
// 错误记入 err 字段（旧语义：不硬错误）。UnpackArgs 错误自带
// process_signature: 前缀。
func ProcessSignature(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var pid uint32
	if err := starlark.UnpackArgs("process_signature", args, kwargs, "pid", &pid); err != nil {
		return nil, err
	}
	info := collectSignature(coreps.NewProcessCache(), pid)
	return starlarkrt.MarshalValue(info), nil
}

// collectSignature 是 process.signature 的 Collect 逻辑体（cache.Get +
// PID 回绕校验 + SHA1 + 签名验证）。
func collectSignature(cache *coreps.ProcessCache, pid uint32) coreps.ProcessSignatureInfo {
	cp := cache.Get(pid)
	if cp == nil || cp.Basic == nil {
		return coreps.ProcessSignatureInfo{Pid: pid, Err: "process not found"}
	}
	if !cache.CheckPidReuse(pid, cp.Basic.CreateTimeRaw) {
		return coreps.ProcessSignatureInfo{Pid: pid, Err: "PID reused or process exited"}
	}

	path := cp.Basic.Path
	if path == "" {
		return coreps.ProcessSignatureInfo{Pid: pid, Err: "process path not available"}
	}

	info := coreps.ProcessSignatureInfo{
		Pid:  pid,
		Path: path,
	}

	// SHA1 (non-critical)
	if sha1Str, err := wcorefxfs.Sha1(path); err == nil {
		info.SHA1 = sha1Str
	}

	// Signature verification (non-critical)
	if sig, err := sec.VerifySignature(path); err == nil && len(sig.Signers) > 0 {
		info.Signer = sig.Signers[0].SubjectCommonName
		info.IsValid = sig.Signers[0].Valid
		if !sig.SigningTime.IsZero() {
			info.TimeStamp = sig.SigningTime.Format("2006-01-02 15:04:05")
		}
	}
	return info
}
