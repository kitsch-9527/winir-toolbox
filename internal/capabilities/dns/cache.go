// Package dns 提供 DNS 能力层的纯 builtin 实现（v3：签名即契约）。
// 由 internal/capabilities 显式注册为 predeclared（dns_cache）。
package dns

import (
	"errors"

	wcdns "github.com/kitsch-9527/wcorefx/dns"
	wxos "github.com/kitsch-9527/wcorefx/sysinfo"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// cacheFn 是 wcorefx/dns.Cache 的注入点（测试给定返回，避免依赖真实 DNS 缓存）。
var cacheFn = wcdns.Cache

// requireWinVistaMsg 是 XP 前置守卫的友好提示（capabilities 在 core 不能 import cmd，内联判断）。
const requireWinVistaMsg = "此命令在 Windows Vista/Server 2008 及以上版本可用"

// majorVersionFn 是 OS 主版本号的注入点（测试模拟 XP）。
var majorVersionFn = func() uint32 {
	v, err := wxos.OSVersion()
	if err != nil {
		return 0
	}
	return v.Major
}

// DnsCache 是 dns_cache builtin：无参，返回 DNS 缓存条目列表。
// XP（MajorVersion < 6）返回友好错误——RequireWinVista 前置校验留 engage/run 侧
// 保留，builtin 内置守卫对齐 star 脚本路径的 XP 行为。
func DnsCache(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if err := starlark.UnpackArgs("dns_cache", args, kwargs); err != nil {
		return nil, err
	}
	if majorVersionFn() < 6 {
		return nil, errors.New(requireWinVistaMsg)
	}
	entries, err := cacheFn()
	return starlarkrt.MarshalResult("dns_cache", entries, err)
}
