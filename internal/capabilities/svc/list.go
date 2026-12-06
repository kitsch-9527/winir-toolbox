package svc

import (
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// SvcList 是 svc_list builtin：无参，返回服务列表（纯 SCM 字段，减薄后无富化）
// list[dict{serviceName, displayName, imagePath, serviceType, startType, state, pid, userName}]。
// 错误统一前缀 svc_list:。
func SvcList(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if err := starlark.UnpackArgs("svc_list", args, kwargs); err != nil {
		return nil, err
	}
	entries, err := GetServices()
	return starlarkrt.MarshalResult("svc_list", entries, err)
}
