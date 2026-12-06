// Package wmi 提供 WMI 能力层的纯 builtin 实现（v3：签名即契约）。
// 由 internal/capabilities 显式注册为 predeclared（wmi_query），
// 不再走 Collector/CommandSpec 声明机制。错误统一前缀 wmi_query:。
// 移植自 legacy collectors/wmi（丢弃 collector.Context/Extract/OutputSchema）。
package wmi

import (
	"fmt"

	wcorefx "github.com/kitsch-9527/wcorefx/wmi"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// WmiQuery 是 wmi_query builtin：query 必填（WQL 语句）；scope 缺省
// root\cimv2（旧 CommandSpec 缺省）。返回 dict{Columns, Rows}。
// 错误统一前缀 wmi_query:。
func WmiQuery(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var query string
	var scope string
	if err := starlark.UnpackArgs("wmi_query", args, kwargs,
		"query", &query,
		"scope?", &scope); err != nil {
		return nil, err
	}
	if scope == "" {
		scope = "root\\cimv2"
	}

	session, err := wcorefx.Connect(scope)
	if err != nil {
		return nil, fmt.Errorf("wmi_query: %w", err)
	}
	defer session.Close()

	result, err := session.Query(query)
	return starlarkrt.MarshalResult("wmi_query", result, err)
}
