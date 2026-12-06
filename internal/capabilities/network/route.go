package network

import (
	"github.com/kitsch-9527/winir-toolbox/internal/kernel/net"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// NetworkRoute 是 network_route builtin：无参，返回路由表列表
// list[dict{Destination,NextHop,Metric}]。开头 Vista 守卫（XP 友好错误）。
// 错误统一前缀 network_route:。
func NetworkRoute(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if err := starlark.UnpackArgs("network_route", args, kwargs); err != nil {
		return nil, err
	}
	if err := requireWinVista(); err != nil {
		return nil, err
	}
	routes, err := net.Route()
	return starlarkrt.MarshalResult("network_route", routes, err)
}
