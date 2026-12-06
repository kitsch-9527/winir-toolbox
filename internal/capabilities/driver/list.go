// Package driver 提供驱动能力层的纯 builtin 实现（v3：签名即契约）。
// 由 internal/capabilities 显式注册为 predeclared（driver_list），
// 不再走 Collector/CommandSpec 声明机制。错误统一前缀 driver_list:。
// 移植自 legacy collectors/driver（丢弃 collector.Context/OutputSchema）。
package driver

import (
	"github.com/kitsch-9527/winir-toolbox/internal/kernel/drv"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// DriverList 是 driver_list builtin：无参，返回已加载驱动列表
// list[dict{name, service_name, display_name, base, size, size_kb, start_type,
// state, load_order_group, path, description, company, version}]。
// 减薄：不内建全文件哈希（@sha1 已砍）；company/version/description（轻量版本资源读）保留。
// 错误统一前缀 driver_list:。
func DriverList(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if err := starlark.UnpackArgs("driver_list", args, kwargs); err != nil {
		return nil, err
	}
	entries, err := drv.GetDriversV2()
	return starlarkrt.MarshalResult("driver_list", entries, err)
}
