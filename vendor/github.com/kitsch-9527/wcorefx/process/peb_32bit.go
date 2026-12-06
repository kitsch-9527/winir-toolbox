//go:build (windows && 386) || (windows && arm)

package process

import (
	"errors"
	"fmt"
	"unsafe"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
	"golang.org/x/sys/windows"
)

// A 32-bit process reads a 32-bit process with the calls of its own
// bitness. It reads a 64-bit process through the NtWow64 functions, which
// exist in the ntdll of 64-bit Windows and not on 32-bit Windows.

// errNoNtWow64 reports that this version of Windows cannot read a 64-bit
// process from a 32-bit one.
var errNoNtWow64 = errors.New("reading a 64-bit process needs 64-bit Windows")

// processBasicInformation32 mirrors the PROCESS_BASIC_INFORMATION structure
// as a 32-bit process has it.
type processBasicInformation32 struct {
	Reserved1       uint32
	PebBaseAddress  uint32
	Reserved2       uint32
	Reserved3       uint32
	UniqueProcessID uint32
	Reserved4       uint32
}

// pebAddress32 returns the address of the process environment block of the
// 32-bit process that handle opens.
func pebAddress32(handle windows.Handle) (uint64, error) {
	var info processBasicInformation32
	if err := windows.NtQueryInformationProcess(
		handle,
		windows.ProcessBasicInformation,
		unsafe.Pointer(&info),
		uint32(unsafe.Sizeof(info)),
		nil,
	); err != nil {
		return 0, err
	}
	if info.PebBaseAddress == 0 {
		return 0, errors.New("the process has no process environment block")
	}
	return uint64(info.PebBaseAddress), nil
}

// pebAddress64 returns the address of the process environment block of the
// 64-bit process that handle opens.
func pebAddress64(handle windows.Handle) (uint64, error) {
	var info processBasicInformation64
	var returned uint32
	err := winapi.NtWow64QueryInformationProcess64(
		handle,
		windows.ProcessBasicInformation,
		unsafe.Pointer(&info),
		uint32(unsafe.Sizeof(info)),
		&returned,
	)
	if errors.Is(err, winapi.ErrUnsupported) {
		return 0, fmt.Errorf("%w: %v", errNoNtWow64, err)
	}
	if err != nil {
		return 0, err
	}
	if info.PebBaseAddress == 0 {
		return 0, errors.New("the process has no process environment block")
	}
	return info.PebBaseAddress, nil
}

// maxAddress is the first address that a 32-bit process cannot query.
const maxAddress uintptr = 0x7fffffff

// readInto32 copies the memory at address in the 32-bit process that handle
// opens into buffer and returns the number of bytes that it copied.
func readInto32(handle windows.Handle, address uint32, buffer []byte) (int, error) {
	if len(buffer) == 0 {
		return 0, nil
	}
	var read uintptr
	err := winapi.NtReadVirtualMemory(handle, uintptr(address), unsafe.Pointer(&buffer[0]), uintptr(len(buffer)), &read)
	return int(read), err
}

// readInto64 copies the memory at address in the 64-bit process that handle
// opens into buffer and returns the number of bytes that it copied.
func readInto64(handle windows.Handle, address uint64, buffer []byte) (int, error) {
	if len(buffer) == 0 {
		return 0, nil
	}
	var readSize uint64
	if err := winapi.NtWow64ReadVirtualMemory64(
		handle,
		address,
		unsafe.Pointer(&buffer[0]),
		uint64(len(buffer)),
		&readSize,
	); err != nil {
		if errors.Is(err, winapi.ErrUnsupported) {
			return 0, fmt.Errorf("%w: %v", errNoNtWow64, err)
		}
		return int(readSize), err
	}
	return int(readSize), nil
}
