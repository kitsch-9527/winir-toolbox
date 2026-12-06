package network

import (
	"github.com/kitsch-9527/winir-toolbox/internal/kernel/net"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// NetworkWfp 是 network_wfp builtin：无参，返回 WFP 过滤器列表
// list[dict{FilterKey,CalloutId,CalloutKey,Name,Description}]。
// 开头 Vista 守卫（XP 友好错误）。错误统一前缀 network_wfp:。
func NetworkWfp(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if err := starlark.UnpackArgs("network_wfp", args, kwargs); err != nil {
		return nil, err
	}
	if err := requireWinVista(); err != nil {
		return nil, err
	}
	filters, err := net.EnumWfpFilters()
	return starlarkrt.MarshalResult("network_wfp", filters, err)
}
