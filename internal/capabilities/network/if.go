package network

import (
	"github.com/kitsch-9527/winir-toolbox/internal/kernel/net"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// NetworkIf 是 network_if builtin：无参，返回网络接口列表
// list[dict{Name,Description,IP,MAC,IsUp,Speed}]。错误统一前缀 network_if:。
func NetworkIf(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if err := starlark.UnpackArgs("network_if", args, kwargs); err != nil {
		return nil, err
	}
	ifaces, err := net.Interfaces()
	return starlarkrt.MarshalResult("network_if", ifaces, err)
}
