// Package os 提供系统信息能力层的纯 builtin 实现（v3：签名即契约）。
// 由 internal/capabilities 显式注册为 predeclared（os_info/os_memory）。
package os

import (
	stdos "os"

	wcorefxos "github.com/kitsch-9527/wcorefx/sysinfo"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// OsInfo 是 os_info builtin：无参，返回系统概览结构化 dict。
// 概览文本由 star 侧拼接，builtin 只返结构化数据。
func OsInfo(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if err := starlark.UnpackArgs("os_info", args, kwargs); err != nil {
		return nil, err
	}

	version, _ := wcorefxos.OSVersion()
	cpu, _ := wcorefxos.CPU()
	hostName, err := stdos.Hostname()
	if err != nil || hostName == "" {
		hostName, _ = wcorefxos.NetBIOSName()
	}
	user, _ := wcorefxos.UserName()
	uptime, _ := wcorefxos.Uptime()
	bootTime, _ := wcorefxos.BootTime()

	info := map[string]any{
		"version":      version.String(),
		"release":      version.Release(),
		"cpu_count":    cpu.LogicalProcessors,
		"host_name":    hostName,
		"user_name":    user,
		"tick_count":   uint64(uptime.Milliseconds()),
		"startup_time": bootTime.Format("2006-01-02 15:04:05"),
	}
	return starlarkrt.MarshalValue(info), nil
}
