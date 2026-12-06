// Package network 提供网络能力层的纯 builtin 实现（v3：签名即契约）。
// 由 internal/capabilities 显式注册为 predeclared（network_ports 等），
// 不再走 Collector/CommandSpec 声明机制。错误统一前缀 network_*:。
// 移植自 legacy collectors/network（丢弃 collector.Context/Extract/DataFieldsFrom）：
// wfp/route 的 Vista 守卫从 cmd_register vistaOnlyCollectors 迁入 builtin 内部
// （capabilities 在 core 不能 import cmd，见 vista.go）。
package network

import (
	"github.com/kitsch-9527/winir-toolbox/internal/kernel/net"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// NetworkPorts 是 network_ports builtin：all?=false, tcp?="", udp?="".
// all 或（tcp 与 udp 均空）→ 全量端口；否则按协议 + IP 版本查询。
// 返回 list[dict{Protocol,Local,Remote,ReadableState,Pid,ProcPath}]。
// 错误统一前缀 network_ports:。
func NetworkPorts(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var all bool
	var tcp string
	var udp string
	if err := starlark.UnpackArgs("network_ports", args, kwargs,
		"all?", &all, "tcp?", &tcp, "udp?", &udp); err != nil {
		return nil, err
	}

	if all || (tcp == "" && udp == "") {
		entries, err := net.ProcInfo(-1)
		return starlarkrt.MarshalResult("network_ports", entries, err)
	}
	if tcp != "" {
		endpoints, err := net.GetEndpoints("tcp", tcp)
		return starlarkrt.MarshalResult("network_ports", endpoints, err)
	}
	endpoints, err := net.GetEndpoints("udp", udp)
	return starlarkrt.MarshalResult("network_ports", endpoints, err)
}
