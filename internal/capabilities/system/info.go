// Package system 提供系统能力层的纯 builtin 实现（v3：签名即契约）。
// 由 internal/capabilities 显式注册为 predeclared（system_info/system_hardware），
// 不再走 Collector/CommandSpec 声明机制。错误统一前缀 system_*:。
// 移植自 legacy collectors/system（丢弃 collector.Context/OutputSchema）。
package system

import (
	coresys "github.com/kitsch-9527/winir-toolbox/internal/kernel/system"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// SystemInfo 是 system_info builtin：无参，返回系统信息 dict
// （os_name/os_version/os_build/os_architecture/processor_count/processor_arch/
// total_physical_mem_mb/available_physical_mem_mb/total_virtual_mem_mb/
// available_virtual_mem_mb/computer_name/domain/system_boot_time/system_locale/
// time_zone/registered_user/registered_org）。错误统一前缀 system_info:。
func SystemInfo(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if err := starlark.UnpackArgs("system_info", args, kwargs); err != nil {
		return nil, err
	}
	info, err := coresys.GetInfo()
	return starlarkrt.MarshalResult("system_info", info, err)
}
