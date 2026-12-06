package system

import (
	coresys "github.com/kitsch-9527/winir-toolbox/internal/kernel/system"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// SystemHardware 是 system_hardware builtin：无参，返回硬件信息 dict
// （cpu/bios/motherboard/memory/gpu/disk）。错误统一前缀 system_hardware:。
func SystemHardware(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if err := starlark.UnpackArgs("system_hardware", args, kwargs); err != nil {
		return nil, err
	}
	info, err := coresys.GetHardware()
	return starlarkrt.MarshalResult("system_hardware", info, err)
}
