// Package registry 提供注册表能力层的纯 builtin 实现（v3：签名即契约）。
// 由 internal/capabilities 显式注册为 predeclared（registry_query 等），
// 不再走 Collector/CommandSpec 声明机制。
package registry

import (
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"

	wcreg "github.com/kitsch-9527/wcorefx/registry"
	kernelreg "github.com/kitsch-9527/winir-toolbox/internal/kernel/registry"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// RegistryQuery 是 registry_query builtin：key 必填, value?="", wow64?=true, wrap?=false。
// 返回：无 value → dict（值名→格式化值）；wrap → list[dict{name,data,image_path,arguments,key_path}]；
// 有 value → 单值 string。错误统一前缀 registry_query:。
func RegistryQuery(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var key string
	var value string
	var wow64 = true
	var wrap bool
	if err := starlark.UnpackArgs("registry_query", args, kwargs,
		"key", &key, "value?", &value, "wow64?", &wow64, "wrap?", &wrap); err != nil {
		return nil, err
	}

	k, err := openKey(key, wow64)
	if err != nil {
		return nil, fmt.Errorf("registry_query: %w", err)
	}
	defer k.Close()

	if value == "" {
		info, err := k.Stat()
		if err != nil {
			return nil, fmt.Errorf("registry_query: %w", err)
		}
		valNames, err := k.ReadValueNames(int(info.ValueCount))
		if err != nil {
			return nil, fmt.Errorf("registry_query: %w", err)
		}
		if wrap {
			items := make([]map[string]any, 0, len(valNames))
			for _, vn := range valNames {
				val, err := readAnyValue(k, vn)
				if err != nil {
					val = "(error)"
				}
				imagePath, args := parseLaunchString(val)
				items = append(items, map[string]any{
					"name":       vn,
					"data":       val,
					"image_path": imagePath,
					"arguments":  args,
					"key_path":   key,
				})
			}
			return starlarkrt.MarshalValue(items), nil
		}
		values := make(map[string]string, len(valNames))
		for _, vn := range valNames {
			val, err := readAnyValue(k, vn)
			if err != nil {
				val = "(error)"
			}
			values[vn] = val
		}
		return starlarkrt.MarshalValue(values), nil
	}

	val, err := readAnyValue(k, value)
	if err != nil {
		return nil, fmt.Errorf("registry_query: read %s\\%s: %w", key, value, err)
	}
	return starlarkrt.MarshalValue(val), nil
}

// ── Registry Value Formatting ──────────────────────────────────────────────

// FormatRegistryValue 将原始注册表数据和类型格式化为可读字符串。
func FormatRegistryValue(data []byte, valtype uint32) string {
	if len(data) == 0 {
		return "(empty)"
	}
	switch valtype {
	case windows.REG_SZ, windows.REG_EXPAND_SZ:
		return utf16BytesToString(data)
	case windows.REG_DWORD:
		if len(data) >= 4 {
			return strconv.FormatUint(uint64(binary.LittleEndian.Uint32(data)), 10)
		}
		return "(invalid)"
	case windows.REG_QWORD:
		if len(data) >= 8 {
			return strconv.FormatUint(binary.LittleEndian.Uint64(data), 10)
		}
		return "(invalid)"
	case windows.REG_MULTI_SZ:
		return utf16MultiBytesToString(data)
	case windows.REG_BINARY:
		return hexDump(data)
	case windows.REG_NONE:
		return "(empty)"
	default:
		if len(data) <= 64 {
			return hexDump(data)
		}
		return fmt.Sprintf("(type:%d,bytes:%d)", valtype, len(data))
	}
}

// utf16BytesToString 将 UTF-16LE 字节解码为字符串。
func utf16BytesToString(data []byte) string {
	if len(data) < 2 {
		return ""
	}
	u := make([]uint16, len(data)/2)
	for i := range u {
		u[i] = binary.LittleEndian.Uint16(data[i*2:])
	}
	return windows.UTF16ToString(u)
}

// utf16MultiBytesToString 将 UTF-16LE MULTI_SZ（双 null 结尾）解码为逗号分隔字符串。
func utf16MultiBytesToString(data []byte) string {
	if len(data) < 4 {
		return ""
	}
	u := make([]uint16, len(data)/2)
	for i := range u {
		u[i] = binary.LittleEndian.Uint16(data[i*2:])
	}
	var parts []string
	start := 0
	for i, v := range u {
		if v == 0 {
			if i > start {
				parts = append(parts, windows.UTF16ToString(u[start:i]))
			}
			if i+1 < len(u) && u[i+1] == 0 {
				break
			}
			start = i + 1
		}
	}
	return strings.Join(parts, ", ")
}

// hexDump 格式化字节为空格分隔的大写十六进制。
func hexDump(data []byte) string {
	if len(data) == 0 {
		return "(empty)"
	}
	const max = 64
	if len(data) > max {
		data = data[:max]
	}
	s := make([]string, len(data))
	for i, b := range data {
		s[i] = fmt.Sprintf("%02X", b)
	}
	return strings.Join(s, " ")
}

// readAnyValue 读取注册表键值并用 FormatRegistryValue 格式化。
func readAnyValue(k registry.Key, name string) (string, error) {
	n, valtype, err := k.GetValue(name, nil)
	if err != nil {
		return "", err
	}
	if n == 0 {
		return FormatRegistryValue(nil, valtype), nil
	}
	buf := make([]byte, n)
	n, _, err = k.GetValue(name, buf)
	if err != nil {
		return "", err
	}
	return FormatRegistryValue(buf[:n], valtype), nil
}

// parseLaunchString parses a launch command string into image path and arguments.
// "C:\path\exe" arg1 arg2 → ("C:\path\exe", "arg1 arg2")
func parseLaunchString(s string) (imagePath, arguments string) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", ""
	}
	if s[0] == '"' {
		end := strings.Index(s[1:], "\"")
		if end >= 0 {
			imagePath = s[1 : 1+end]
			arguments = strings.TrimSpace(s[1+end+1:])
		} else {
			imagePath = s[1:]
		}
	} else {
		parts := strings.SplitN(s, " ", 2)
		imagePath = parts[0]
		if len(parts) > 1 {
			arguments = parts[1]
		}
	}
	return
}

func openKey(path string, wow64 ...bool) (registry.Key, error) {
	root, subKey, err := wcreg.ParsePath(path)
	if err != nil {
		// 无前缀时默认 LOCAL_MACHINE
		root = registry.LOCAL_MACHINE
		subKey = path
	}
	access := uint32(registry.READ)
	useWow64 := true
	if len(wow64) > 0 {
		useWow64 = wow64[0]
	}
	if useWow64 && kernelreg.NeedWow64Key() {
		access |= registry.WOW64_64KEY
	}
	return registry.OpenKey(root, subKey, access)
}
