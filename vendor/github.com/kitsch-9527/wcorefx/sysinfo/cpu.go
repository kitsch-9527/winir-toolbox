//go:build windows

package sysinfo

import (
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
	"golang.org/x/sys/windows"
)

// Architecture is an instruction set architecture as Windows reports it in
// SYSTEM_INFO.
type Architecture uint16

const (
	// Intel is the 32-bit x86 architecture.
	Intel Architecture = 0
	// ARM is the 32-bit ARM architecture.
	ARM Architecture = 5
	// IA64 is the Itanium architecture.
	IA64 Architecture = 6
	// AMD64 is the 64-bit x86 architecture.
	AMD64 Architecture = 9
	// ARM64 is the 64-bit ARM architecture.
	ARM64 Architecture = 12
)

// String returns the name of the architecture, which is the name that Go
// uses in GOARCH where Go supports it, or the value in parentheses when it
// is none of the above.
func (a Architecture) String() string {
	switch a {
	case Intel:
		return "386"
	case ARM:
		return "arm"
	case IA64:
		return "ia64"
	case AMD64:
		return "amd64"
	case ARM64:
		return "arm64"
	}
	return fmt.Sprintf("Architecture(%d)", uint16(a))
}

// CPUArchitecture returns the architecture of the processor. A 32-bit
// process on 64-bit Windows gets the 64-bit architecture and not the one
// that WoW64 presents to it.
func CPUArchitecture() Architecture {
	return Architecture(nativeSystemInfo().ProcessorArchitecture)
}

// Is64Bit reports whether the processor of the system has a 64-bit
// architecture.
func Is64Bit() bool {
	switch CPUArchitecture() {
	case AMD64, IA64, ARM64:
		return true
	}
	return false
}

// CPUInfo describes the processor of the system.
type CPUInfo struct {
	// Model is the name of the processor, such as
	// "Intel(R) Core(TM) i7-10700K CPU @ 3.80GHz".
	Model string
	// Vendor identifies the manufacturer of the processor, such as
	// "GenuineIntel".
	Vendor string
	// MHz is the maximum clock speed of the processor in MHz as Windows
	// records it. It is zero when Windows does not record it.
	MHz float64
	// Cores and LogicalProcessors are the numbers of physical cores and of
	// logical processors over all processor groups. When Windows does not
	// report the cores, Cores is the number of logical processors.
	Cores             int
	LogicalProcessors int
	// Architecture is the architecture of the processor.
	Architecture Architecture
}

// cpuKey is the registry key that describes the first processor of the
// system. Its values apply to all processors of a symmetric
// multiprocessor.
const cpuKey = `HARDWARE\DESCRIPTION\System\CentralProcessor\0`

// CPU returns information about the processor of the system.
func CPU() (CPUInfo, error) {
	key, err := openRegistryKey(cpuKey)
	if err != nil {
		return CPUInfo{}, err
	}
	defer key.Close()

	model, err := registryString(key, "ProcessorNameString")
	if err != nil {
		return CPUInfo{}, err
	}
	info := CPUInfo{
		Model:             strings.TrimSpace(model),
		Vendor:            optionalRegistryString(key, "VendorIdentifier"),
		Cores:             physicalCores(),
		LogicalProcessors: logicalProcessors(),
		Architecture:      CPUArchitecture(),
	}
	if mhz, _, err := key.GetIntegerValue("~MHz"); err == nil {
		info.MHz = float64(mhz)
	}
	return info, nil
}

// CPUTimes is the time that the processors have spent in each state.
type CPUTimes struct {
	// User is the time spent in user mode.
	User time.Duration
	// System is the time spent in kernel mode, not counting the idle time.
	System time.Duration
	// Idle is the time during which the processors had nothing to do.
	Idle time.Duration
}

// SystemTimes returns the time that the processors have spent in each state
// since the system was started.
func SystemTimes() (CPUTimes, error) {
	var idle, kernel, user winapi.Filetime
	if err := winapi.GetSystemTimes(&idle, &kernel, &user); err != nil {
		return CPUTimes{}, fmt.Errorf("query system times: %w", err)
	}
	// The kernel time includes the idle time.
	return CPUTimes{
		User:   time.Duration(user.Nanoseconds()),
		System: time.Duration(kernel.Nanoseconds() - idle.Nanoseconds()),
		Idle:   time.Duration(idle.Nanoseconds()),
	}, nil
}

// nativeSystemInfo returns the information that GetNativeSystemInfo reports.
func nativeSystemInfo() winapi.SystemInfo {
	var info winapi.SystemInfo
	// GetNativeSystemInfo returns nothing, so the result of the call does
	// not say anything about success.
	winapi.GetNativeSystemInfo(&info)
	return info
}

// logicalProcessors returns the number of logical processors over all
// processor groups. Windows versions before 7 do not have
// GetActiveProcessorCount; there the number is the one of the first
// processor group.
func logicalProcessors() int {
	count, err := winapi.GetActiveProcessorCount(windows.ALL_PROCESSOR_GROUPS)
	if err == nil && count > 0 {
		return int(count)
	}
	return int(nativeSystemInfo().NumberOfProcessors)
}

const (
	relationProcessorCore = 0 // LOGICAL_PROCESSOR_RELATIONSHIP
	// relationHeaderSize is the size of the Relationship and Size fields
	// that every SYSTEM_LOGICAL_PROCESSOR_INFORMATION_EX record starts
	// with.
	relationHeaderSize = 8
)

// physicalCores returns the number of physical cores over all processor
// groups. Windows versions before 7 do not have
// GetLogicalProcessorInformationEx; there the number is the one of the
// logical processors.
func physicalCores() int {
	// The first call asks for the size of the buffer, which Windows reports
	// with ERROR_INSUFFICIENT_BUFFER.
	size, err := winapi.GetLogicalProcessorInformationEx(relationProcessorCore, nil, 0)
	if !errors.Is(err, windows.ERROR_INSUFFICIENT_BUFFER) || size == 0 {
		return logicalProcessors()
	}
	buffer := make([]byte, size)
	if _, err := winapi.GetLogicalProcessorInformationEx(relationProcessorCore, &buffer[0], size); err != nil {
		return logicalProcessors()
	}
	return countRelations(buffer, relationProcessorCore)
}

// countRelations counts the records in buffer, which is what
// GetLogicalProcessorInformationEx returned, that have the relationship.
// It stops at the first record that does not fit into the buffer.
func countRelations(buffer []byte, relationship uint32) int {
	var count int
	for offset := 0; len(buffer)-offset >= relationHeaderSize; {
		record := buffer[offset:]
		size := int(binary.LittleEndian.Uint32(record[4:]))
		if size < relationHeaderSize || size > len(record) {
			break
		}
		if binary.LittleEndian.Uint32(record) == relationship {
			count++
		}
		offset += size
	}
	return count
}
