package process

import (
	"fmt"

	ps "github.com/kitsch-9527/wcorefx/process"
	coreps "github.com/kitsch-9527/winir-toolbox/internal/process"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// ProcessProtection 是 process_protection builtin：pid 必填，返回
// dict{pid, protected, level?, type?, signer?, err?}。PPL 查询为 Win8.1+，
// 更早系统 err=版本不支持（XP 友好错误，不硬错误）。
func ProcessProtection(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var pid uint32
	if err := starlark.UnpackArgs("process_protection", args, kwargs, "pid", &pid); err != nil {
		return nil, err
	}
	info := collectProtection(pid)
	return starlarkrt.MarshalValue(info), nil
}

// collectProtection 是 process.protection 的 Collect 逻辑体
// （ProcessProtectionInfo class 61；未保护进程 → protected=false 无错误）。
func collectProtection(pid uint32) coreps.ProcessProtectionInfo {
	p, err := ps.Open(pid)
	if err != nil {
		return coreps.ProcessProtectionInfo{Pid: pid, Err: err.Error()}
	}
	defer p.Close()

	prot, err := p.Protection()
	if err != nil {
		return coreps.ProcessProtectionInfo{Pid: pid, Err: err.Error()}
	}
	if prot.Type == ps.ProtectionNone {
		return coreps.ProcessProtectionInfo{Pid: pid}
	}
	return coreps.ProcessProtectionInfo{
		Pid:       pid,
		Protected: true,
		Level:     fmt.Sprintf("%d", prot.Type),
		// wcorefx v1.1.0 exposes the protection level and signer but not the
		// separate light/full type nibble; keep the field empty rather than
		// inventing a value.
		Signer: protectionSignerName(prot.Signer),
	}
}

// protectionSignerName keeps the lowercase names that the existing schema
// used; ProtectionSigner.String() returns display names such as "Authenticode".
func protectionSignerName(s ps.ProtectionSigner) string {
	switch s {
	case ps.SignerAuthenticode:
		return "authenticode"
	case ps.SignerCodeGen:
		return "codegen"
	case ps.SignerAntimalware:
		return "antimalware"
	case ps.SignerLsa:
		return "lsa"
	case ps.SignerWindows:
		return "windows"
	case ps.SignerWinTcb:
		return "wintcb"
	case ps.SignerWinSystem:
		return "win_system"
	case ps.SignerApp:
		return "app"
	default:
		return "none"
	}
}
