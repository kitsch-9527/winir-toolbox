package registry

import (
	"fmt"

	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// RegistryListKeys 是 registry_list_keys builtin：key 必填, wow64?=true, wrap?=false。
// 返回：wrap → list[dict{name,full_path}]；!wrap → list[string]（子键名）。
// builtin 默认 wrap=false（去透传层：对齐历史星接口，旧 CommandSpec legacy 已删）。
// wrap 是「值形状」参数（非 Result 包装），与 err.wrap helper 撞名注记见 err.star。
func RegistryListKeys(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var key string
	var wow64 = true
	var wrap bool
	if err := starlark.UnpackArgs("registry_list_keys", args, kwargs,
		"key", &key, "wow64?", &wow64, "wrap?", &wrap); err != nil {
		return nil, err
	}

	k, err := openKey(key, wow64)
	if err != nil {
		return nil, fmt.Errorf("registry_list_keys: %w", err)
	}
	defer k.Close()

	info, err := k.Stat()
	if err != nil {
		return nil, fmt.Errorf("registry_list_keys: %w", err)
	}
	names, err := k.ReadSubKeyNames(int(info.SubKeyCount))
	if err != nil {
		return nil, fmt.Errorf("registry_list_keys: %w", err)
	}

	if !wrap {
		return starlarkrt.MarshalValue(names), nil
	}
	items := make([]map[string]any, 0, len(names))
	for _, name := range names {
		items = append(items, map[string]any{
			"name":      name,
			"full_path": key + "\\" + name,
		})
	}
	return starlarkrt.MarshalValue(items), nil
}
