//go:build 386

package etw

import (
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// stopTrace 停止会话并收尾 ETL 文件（386：ControlTraceW 首个参数 TRACEHANDLE 是
// ULONG64，需按双字拆分；传 0 句柄 + 会话名按名停止，双字 (0,0)）。
func stopTrace(sessionName string, handle uintptr, props []byte) error {
	sn, err := windows.UTF16PtrFromString(sessionName)
	if err != nil {
		return err
	}
	r1, _, _ := procControlTrace.Call(
		0, // TRACEHANDLE 低字（0 = 按 SessionName 查找）
		0, // TRACEHANDLE 高字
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
// 386 调用约定：ULONG64 参数（TRACEHANDLE、MatchAny/AllKeyword）按低/高双字拆分，
// 每个占 2 个 32 位字；小端序下句柄值落在低字。
func enableTraceProvider(handle uintptr, g *windows.GUID) error {
	any := uint64(traceMatchAnyAll) // 变量化后截断（常量直接转换会溢出）
	anyLow := uintptr(uint32(any))
	anyHigh := uintptr(uint32(any >> 32))
	r1, _, _ := procEnableTraceEx2.Call(
		handle, // TRACEHANDLE 低字
		0,      // TRACEHANDLE 高字（句柄值在低 32 位）
		uintptr(unsafe.Pointer(g)),
		eventControlCodeEnable,
		traceLevelAll,
		anyLow, anyHigh, // MatchAnyKeyword (ULONGLONG)
		0, 0, // MatchAllKeyword = 0
		0, // Timeout
		0, // EnableParameters = NULL
	)
	if r1 != 0 {
		return fmt.Errorf("EnableTraceEx2: %s (0x%X)", syscall.Errno(r1).Error(), r1)
	}
	return nil
}
