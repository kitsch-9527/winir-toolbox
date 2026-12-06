package registry

import (
	"fmt"
	"os"
	"path/filepath"

	wcreg "github.com/kitsch-9527/wcorefx/registry"
	kernelreg "github.com/kitsch-9527/winir-toolbox/internal/kernel/registry"
	"go.starlark.net/starlark"
	"golang.org/x/sys/windows/registry"
)

// RegistryExport 是 registry_export builtin：key/output 必填, wow64?=true, skip_errors?=true。
// 成功返回 None（——调用点不消费返回值，只依赖错误路径）。
func RegistryExport(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var key string
	var output string
	var wow64 = true
	var skipErrors = true
	if err := starlark.UnpackArgs("registry_export", args, kwargs,
		"key", &key, "output", &output,
		"wow64?", &wow64, "skip_errors?", &skipErrors); err != nil {
		return nil, err
	}

	dir := filepath.Dir(output)
	if dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("registry_export: create output dir: %w", err)
		}
	}

	root, subKey, err := wcreg.ParsePath(key)
	if err != nil {
		root = registry.LOCAL_MACHINE
		subKey = key
	}

	// XP 兼容：NeedWow64Key() 在 32-bit XP 上返回 false，不会附加 WOW64_64KEY
	extraAccess := uint32(0)
	if wow64 && kernelreg.NeedWow64Key() {
		extraAccess = registry.WOW64_64KEY
	}

	if err := kernelreg.ExportWithAccess(root, subKey, output, extraAccess, skipErrors); err != nil {
		return nil, fmt.Errorf("registry_export: %w", err)
	}
	return starlark.None, nil
}
