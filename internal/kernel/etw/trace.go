// Package etw 提供 Windows ETW（事件跟踪）原生能力。
//
// 用途：启用 Windows Update provider 的 ETW 跟踪会话，等待一段时间后停止，
// 产出一份可离线解码的 .etl 文件（等价于 Get-WindowsUpdateLog 的采集侧，
// 但解码交给分析机上的 tracerpt / WPA，本机零解码）。
//
// 布局说明：EVENT_TRACE_PROPERTIES 结构在 386 与 amd64 上仅 LoggerThreadId
// （HANDLE，4/8 字节）及随后的两个偏移字段位置不同。本实现按运行时
// unsafe.Sizeof(uintptr) 计算偏移，两种架构均安全。
package etw

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	modAdvapi32        = windows.NewLazySystemDLL("advapi32.dll")
	procStartTrace     = modAdvapi32.NewProc("StartTraceW")
	procControlTrace   = modAdvapi32.NewProc("ControlTraceW")
	procEnableTraceEx2 = modAdvapi32.NewProc("EnableTraceEx2")
)

// ETW 常量（调用层按架构拆分 64 位参数，见 enable_amd64.go / enable_386.go）。
const (
	eventTraceControlStop   uintptr = 0 // EVENT_TRACE_CONTROL_STOP
	eventControlCodeEnable  uintptr = 1 // EVENT_CONTROL_CODE_ENABLE_PROVIDER
	traceLevelAll           uintptr = 0xFF
	traceMatchAnyAll        uint64  = 0xFFFFFFFFFFFFFFFF
	traceFileModeSequential uint32  = 0x00000001
)

// wuProviders 是 Windows Update 相关 ETW provider（best-effort 启用）。
// 来自 WU provider 注册的公开 GUID。
var wuProviders = []windows.GUID{
	{Data1: 0x945b2073, Data2: 0x198c, Data3: 0x4674, Data4: [8]byte{0x93, 0xc9, 0x1c, 0xa9, 0x4a, 0xa3, 0xd3, 0x6f}}, // Microsoft-Windows-WindowsUpdateClient
	{Data1: 0x9559d06e, Data2: 0x073d, Data3: 0x4dfa, Data4: [8]byte{0xb3, 0x3c, 0xbd, 0x60, 0x22, 0x53, 0xec, 0x69}}, // Microsoft-Windows-WindowsUpdateManager
	{Data1: 0xc6b30ad2, Data2: 0xcdf5, Data3: 0x46ee, Data4: [8]byte{0x88, 0x6e, 0x8a, 0x0f, 0xc4, 0x0d, 0xc8, 0xb8}}, // Microsoft-Windows-WindowsUpdateProvider
	{Data1: 0xef1cc15b, Data2: 0x46c1, Data3: 0x414e, Data4: [8]byte{0xb7, 0x6e, 0x9a, 0x09, 0xd5, 0xd9, 0x0d, 0x4d}}, // Microsoft-Windows-Bits-Client
}

// EVENT_TRACE_PROPERTIES 字段偏移（相对结构体起始，字节）。
//
// WNODE_HEADER 权威布局（wmistr.h，两种架构均为 48 字节）：
//
//	BufferSize(0) ProviderId(4) HistoricalContext union(8, 8B)
//	CountLost/KernelHandle/TimeStamp union(16, 8B) GUID(24, 16B)
//	ClientContext(40) Flags(44) → sizeof=48
//
// EVENT_TRACE_PROPERTIES = Wnode(48) + 14×ULONG(56) → 字段从 104 起。
// 386 与 amd64 仅 LoggerThreadId（HANDLE，4/8 字节）及随后的偏移字段位置不同，
// LoggerThreadId 本身固定在 104（两种架构均 8 对齐）。
const (
	etpWnodeBufferSize     = 0   // WNODE_HEADER.BufferSize（整个 buffer 大小）
	etpWnodeFlags          = 44  // WNODE_HEADER.Flags（WNODE_FLAG_TRACED_GUID）
	etpBufferSize          = 48  // BufferSize（每个 buffer 的 KB 数）
	etpMinimumBuffers      = 52  // MinimumBuffers
	etpMaximumBuffers      = 56  // MaximumBuffers
	etpMaximumFileSize     = 60  // MaximumFileSize
	etpLogFileMode         = 64  // LogFileMode
	etpFlushTimer          = 68  // FlushTimer
	etpEnableFlags         = 72  // EnableFlags
	etpAgeLimit            = 76  // AgeLimit
	etpNumberOfBuffers     = 80  // NumberOfBuffers
	etpFreeBuffers         = 84  // FreeBuffers
	etpEventsLost          = 88  // EventsLost
	etpBuffersWritten      = 92  // BuffersWritten
	etpLogBuffersLost      = 96  // LogBuffersLost
	etpRealTimeBuffersLost = 100 // RealTimeBuffersLost
	etpLoggerThreadID      = 104 // LoggerThreadId (HANDLE, 4 或 8 字节，两架构均 8 对齐)
)

// wnodeFlagTracedGuid 标记 ETW 跟踪会话（StartTraceW 用）。
const wnodeFlagTracedGuid uint32 = 0x00020000

// buildTraceProperties 构造 EVENT_TRACE_PROPERTIES buffer（结构体 + logger 名 + 文件名）。
// 返回的 []byte 可直接传给 StartTraceW / ControlTraceW。
func buildTraceProperties(sessionName, logFile string) ([]byte, error) {
	ptrSize := uintptr(unsafe.Sizeof(uintptr(0)))
	ofsLogFileName := etpLoggerThreadID + ptrSize
	ofsLoggerName := ofsLogFileName + 4
	// 结构体 = LoggerThreadId(104..104+ptrSize) + LogFileNameOffset(4) + LoggerNameOffset(4)
	structSize := (112 + ptrSize + 7) &^ 7 // 386: 116→120; amd64: 120

	loggerW, err := windows.UTF16FromString(sessionName)
	if err != nil {
		return nil, err
	}
	fileW, err := windows.UTF16FromString(logFile)
	if err != nil {
		return nil, err
	}
	loggerBytes := make([]byte, len(loggerW)*2)
	fileBytes := make([]byte, len(fileW)*2)
	for i, u := range loggerW {
		binary.LittleEndian.PutUint16(loggerBytes[i*2:], u)
	}
	for i, u := range fileW {
		binary.LittleEndian.PutUint16(fileBytes[i*2:], u)
	}

	total := int(structSize) + len(loggerBytes) + len(fileBytes)
	buf := make([]byte, total)
	le := binary.LittleEndian

	le.PutUint32(buf[etpWnodeBufferSize:], uint32(total))
	le.PutUint32(buf[etpWnodeFlags:], wnodeFlagTracedGuid)
	le.PutUint32(buf[etpBufferSize:], 64) // 64 KB/缓冲
	le.PutUint32(buf[etpMinimumBuffers:], 2)
	le.PutUint32(buf[etpMaximumBuffers:], 32)
	le.PutUint32(buf[etpLogFileMode:], traceFileModeSequential)
	le.PutUint32(buf[ofsLogFileName:], uint32(int(structSize)+len(loggerBytes)))
	le.PutUint32(buf[ofsLoggerName:], uint32(structSize))

	copy(buf[int(structSize):], loggerBytes)
	copy(buf[int(structSize)+len(loggerBytes):], fileBytes)
	return buf, nil
}

// startTrace 创建文件型 ETW 跟踪会话，返回会话句柄。
// TRACEHANDLE 在 32 位 Windows 上是 ULONG64（8 字节），out-param 必须用 uint64
// 承接，否则 386 上会越界写坏栈。
func startTrace(sessionName string, props []byte) (uintptr, error) {
	sn, err := windows.UTF16PtrFromString(sessionName)
	if err != nil {
		return 0, err
	}
	var handle uint64
	r1, _, _ := procStartTrace.Call(
		uintptr(unsafe.Pointer(&handle)),
		uintptr(unsafe.Pointer(sn)),
		uintptr(unsafe.Pointer(&props[0])),
	)
	if r1 != 0 {
		return 0, fmt.Errorf("StartTraceW: %s (0x%X)", syscall.Errno(r1).Error(), r1)
	}
	// 386：句柄值落在低 32 位；amd64：完整 64 位
	return uintptr(handle), nil
}

// Trace 启用 Windows Update ETW 跟踪，等待 seconds 秒后停止，产出 output .etl 文件。
// provider 启用为 best-effort：个别 provider 失败不影响会话本身。
func Trace(output string, seconds int) error {
	if output == "" {
		return fmt.Errorf("etw: output path required")
	}
	// EnableTraceEx2 是 Vista+ 导出。LazyProc.Call 在符号缺失时 panic（mustFind），
	// 必须在调用前 Find()，把 XP 上的失败变成可读错误。
	if err := procEnableTraceEx2.Find(); err != nil {
		return fmt.Errorf("etw: Windows Vista or later required (EnableTraceEx2 unavailable): %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(output), 0755); err != nil {
		return fmt.Errorf("etw: mkdir %s: %w", filepath.Dir(output), err)
	}

	sessionName := fmt.Sprintf("PatchKB%d", os.Getpid())
	props, err := buildTraceProperties(sessionName, output)
	if err != nil {
		return fmt.Errorf("etw: build properties: %w", err)
	}

	handle, err := startTrace(sessionName, props)
	if err != nil {
		return err
	}
	stopped := false
	defer func() {
		if !stopped {
			_ = stopTrace(sessionName, handle, props)
		}
	}()

	for _, g := range wuProviders {
		if err := enableTraceProvider(handle, &g); err != nil {
			// best-effort：忽略单个 provider 启用失败
			_ = err
		}
	}

	if seconds < 1 {
		seconds = 1
	}
	time.Sleep(time.Duration(seconds) * time.Second)

	if err := stopTrace(sessionName, handle, props); err != nil {
		return fmt.Errorf("etw: %w", err)
	}
	stopped = true

	if _, err := os.Stat(output); err != nil {
		return fmt.Errorf("etw: output %s not created: %w", output, err)
	}
	return nil
}
