package network

import (
	"fmt"

	"github.com/kitsch-9527/winir-toolbox/internal/kernel/net"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// NetworkAdapterDetail 是 network_adapter_detail builtin：name?="".
// name 非空 → 精确匹配单网卡 dict（json tag 键，含 DHCP/DNS/MTU/NetBIOS 等）；
// name 空 → 全部网卡 list[dict]。错误统一前缀 network_adapter_detail:。
// 旧 CommandSpec 的 all 参数 Collect 未使用（默认即全部），不暴露。
// Vista+ only：GAA_FLAG_INCLUDE_GATEWAYS 与 IpAdapterAddresses 的尾部字段
// （link speed / gateway / DHCP server）都是 Vista 布局，XP 记录更短。
func NetworkAdapterDetail(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var name string
	if err := starlark.UnpackArgs("network_adapter_detail", args, kwargs,
		"name?", &name); err != nil {
		return nil, err
	}
	if err := requireWinVista(); err != nil {
		return nil, fmt.Errorf("network_adapter_detail: %w", err)
	}

	if name != "" {
		detail, err := net.GetAdapterDetail(name)
		if err != nil {
			return nil, fmt.Errorf("network_adapter_detail: %w", err)
		}
		if detail == nil {
			return nil, fmt.Errorf("network_adapter_detail: 未找到网卡: %q", name)
		}
		return starlarkrt.MarshalValue(*detail), nil
	}

	details, err := net.GetAllAdapterDetails()
	if err != nil {
		return nil, fmt.Errorf("network_adapter_detail: %w", err)
	}
	if len(details) == 0 {
		return starlarkrt.MarshalValue([]net.AdapterDetail{}), nil
	}
	return starlarkrt.MarshalValue(details), nil
}
