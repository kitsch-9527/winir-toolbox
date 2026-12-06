// Package sec 提供权限能力层的纯 builtin 实现（v3：签名即契约）。
// 由 internal/capabilities 显式注册为 predeclared（sec_elevation）。
// 移植自 legacy collectors/sec（丢弃 collector.Context/OutputSchema）。
// sec 是纯计算模块：lib/sec.star 直接暴露（不包 Result），调用点自行决定处理。
package sec

import (
	"fmt"

	wcorefxsec "github.com/kitsch-9527/wcorefx/security"
	"go.starlark.net/starlark"
	"golang.org/x/sys/windows"
)

// SecElevation 是 sec_elevation builtin：无参，返回当前进程是否提升权限（bool）。
// 错误统一前缀 sec_elevation:。
func SecElevation(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if err := starlark.UnpackArgs("sec_elevation", args, kwargs); err != nil {
		return nil, err
	}
	procH := windows.CurrentProcess()
	elevated, err := wcorefxsec.IsProcessElevated(procH)
	if err != nil {
		return nil, fmt.Errorf("sec_elevation: %w", err)
	}
	return starlark.Bool(elevated), nil
}
