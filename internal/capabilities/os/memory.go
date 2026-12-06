package os

import (
	"fmt"

	wcorefxos "github.com/kitsch-9527/wcorefx/sysinfo"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// memoryFn 是 sysinfo.Memory 的注入点（测试给定返回，避免依赖真实内存数据）。
var memoryFn = wcorefxos.Memory

// OsMemory 是 os_memory builtin：无参，返回系统内存信息 dict。
// 与 OsInfo 同包注册（os_info/os_memory）；错误统一前缀 os_memory:。
func OsMemory(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if err := starlark.UnpackArgs("os_memory", args, kwargs); err != nil {
		return nil, err
	}
	mem, err := memoryFn()
	if err != nil {
		return nil, fmt.Errorf("os_memory: %w", err)
	}
	info := map[string]any{
		"total_physical":     mem.Total,
		"available_physical": mem.Available,
		"used_physical":      mem.Total - mem.Available,
		"total_virtual":      mem.CommitLimit,
		"available_virtual":  mem.CommitLimit - mem.CommitTotal,
		"used_virtual":       mem.CommitTotal,
		"memory_load":        mem.Load,
	}
	return starlarkrt.MarshalValue(info), nil
}
