package windows

import (
	"fmt"
	"strings"
	"unsafe"

	"go.starlark.net/starlark"
	"golang.org/x/sys/windows"
)

// procSHLoadIndirectString 解析间接字符串（shlwapi SHLoadIndirectString——Unicode-only，
// 导出名无 W 后缀）。
var procSHLoadIndirectString = windows.NewLazySystemDLL("shlwapi.dll").NewProc("SHLoadIndirectString")

// IndirectString 是 windows_indirect_string builtin：value 必填，解析间接字符串
// （服务/驱动显示名 `@path,-resID` → 本地化串，shlwapi SHLoadIndirectStringW）。
// 非 `@` 前缀 → 原样；解析失败 → 原样（证据不丢）。错误统一前缀 windows_indirect_string:。
// 纯原语（XP nt51 386 可用）。
//
// 用法（star 侧经 @std:windows 包装为 Result）：
//
//	windows.indirect_string("@%SystemRoot%\\system32\\AxInstSV.dll,-103")
//
// → ActiveX Installer (AxInstSV)
func IndirectString(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var s string
	if err := starlark.UnpackArgs("windows_indirect_string", args, kwargs, "value", &s); err != nil {
		return nil, err
	}
	resolved, err := indirectString(s)
	if err != nil {
		return nil, fmt.Errorf("windows_indirect_string: %w", err)
	}
	return starlark.String(resolved), nil
}

// indirectString 解析间接字符串；非 `@` 前缀或解析失败 → 原样返回（证据不丢）。
func indirectString(s string) (string, error) {
	if !strings.HasPrefix(s, "@") {
		return s, nil
	}
	src, err := windows.UTF16PtrFromString(s)
	if err != nil {
		return s, err
	}
	buf := make([]uint16, 2048)
	r1, _, _ := procSHLoadIndirectString.Call(
		uintptr(unsafe.Pointer(src)),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
		0, // ppvReserved 可为 NULL
	)
	if r1 != 0 { // S_OK == 0；失败 → 原样
		return s, nil
	}
	return windows.UTF16ToString(buf), nil
}
