//go:build windows

package winapi

import (
	"errors"
	"fmt"
	"unsafe"
)

// The procedures that Windows XP does not have. A generated wrapper calls
// LazyProc.Addr, which panics where the export is missing, so these
// procedures go through the lazy loading of Proc, which reports the absence
// as an error instead.

var (
	procGetTickCount64                   = NewProc("kernel32.dll", "GetTickCount64")
	procGetActiveProcessorCount          = NewProc("kernel32.dll", "GetActiveProcessorCount")
	procGetSystemDefaultLocaleName       = NewProc("kernel32.dll", "GetSystemDefaultLocaleName")
	procGetLogicalProcessorInformationEx = NewProc("kernel32.dll", "GetLogicalProcessorInformationEx")
)

// ErrUnsupported reports that this version of Windows does not have the
// procedure.
var ErrUnsupported = errors.New("not supported on this version of Windows")

// unsupported wraps the error of a procedure that the version of Windows
// does not have.
func unsupported(err error) error {
	return fmt.Errorf("%w: %v", ErrUnsupported, err)
}

// GetTickCount64 returns the number of milliseconds since the system
// started.
func GetTickCount64() (uint64, error) {
	ms, err := procGetTickCount64.CallRet()
	if err != nil {
		return 0, unsupported(err)
	}
	return uint64(ms), nil
}

// GetActiveProcessorCount returns the number of logical processors in the
// processor group group.
func GetActiveProcessorCount(group uint16) (uint32, error) {
	n, err := procGetActiveProcessorCount.CallRet(uintptr(group))
	if err != nil {
		return 0, unsupported(err)
	}
	return uint32(n), nil
}

// GetSystemDefaultLocaleName returns the name of the locale of the system,
// such as "en-US", in buffer, which has room for size characters.
func GetSystemDefaultLocaleName(buffer *uint16, size int32) (int32, error) {
	n, err := procGetSystemDefaultLocaleName.CallRet(uintptr(unsafe.Pointer(buffer)), uintptr(size))
	if err != nil {
		return 0, unsupported(err)
	}
	return int32(n), nil
}

// GetLogicalProcessorInformationEx fills buffer with the relationships of
// the processors that relationship selects, and returns the number of bytes
// that the buffer needs. It reports an error with ERROR_INSUFFICIENT_BUFFER
// when buffer is too small, together with the size that it needs.
func GetLogicalProcessorInformationEx(relationship uint32, buffer *byte, size uint32) (uint32, error) {
	needed, err := procGetLogicalProcessorInformationEx.CallRet(
		uintptr(relationship),
		uintptr(unsafe.Pointer(buffer)),
		uintptr(size),
		uintptr(0),
	)
	if err != nil {
		return uint32(needed), err
	}
	return uint32(needed), nil
}
