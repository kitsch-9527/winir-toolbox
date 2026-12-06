//go:build amd64

package etw

import (
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// stopTrace 停止会话并收尾 ETL 文件（amd64：TRACEHANDLE 即 64 位 uintptr）。
func stopTrace(sessionName string, handle uintptr, props []byte) error {
	sn, err := windows.UTF16PtrFromString(sessionName)
	if err != nil {
		return err
	}
	r1, _, _ := procControlTrace.Call(
		handle,
		uintptr(unsafe.Pointer(sn)),
		uintptr(unsafe.Pointer(&props[0])),
		eventTraceControlStop,
	)
	if r1 != 0 {
		return fmt.Errorf("ControlTraceW: %s (0x%X)", syscall.Errno(r1).Error(), r1)
	}
	return nil
}

// enableTraceProvider 启用单个 ETW provider（best-effort）。
func enableTraceProvider(handle uintptr, g *windows.GUID) error {
	r1, _, _ := procEnableTraceEx2.Call(
		handle,
		uintptr(unsafe.Pointer(g)),
		eventControlCodeEnable,
		traceLevelAll,
		uintptr(traceMatchAnyAll), // MatchAnyKeyword (ULONGLONG)
		0,                         // MatchAllKeyword
		0,                         // Timeout
		0,                         // EnableParameters = NULL
	)
	if r1 != 0 {
		return fmt.Errorf("EnableTraceEx2: %s (0x%X)", syscall.Errno(r1).Error(), r1)
	}
	return nil
}
