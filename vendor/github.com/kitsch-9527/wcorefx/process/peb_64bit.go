//go:build (windows && amd64) || (windows && arm64)

package process

import (
	"errors"
	"unsafe"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
	"golang.org/x/sys/windows"
)

// A 64-bit process reads the memory of a 32-bit and of a 64-bit process
// alike. The address of the process environment block is what differs: a
// 32-bit process under WoW64 has a 32-bit one next to the 64-bit one.

// pebAddress32 returns the address of the 32-bit process environment block
// of the process that handle opens, which is a 32-bit process under WoW64.
func pebAddress32(handle windows.Handle) (uint64, error) {
	var peb uintptr
	if err := windows.NtQueryInformationProcess(
		handle,
		windows.ProcessWow64Information,
		unsafe.Pointer(&peb),
		uint32(unsafe.Sizeof(peb)),
		nil,
	); err != nil {
		return 0, err
	}
	if peb == 0 {
		return 0, errors.New("the process is not a 32-bit process")
	}
	return uint64(peb), nil
}

// pebAddress64 returns the address of the process environment block of the
// 64-bit process that handle opens.
func pebAddress64(handle windows.Handle) (uint64, error) {
	var info processBasicInformation64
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

// maxAddress is the first address that a process cannot query.
const maxAddress uintptr = 0x7fffffff0000

// readInto32 copies the memory at address in the 32-bit process that handle
// opens into buffer and returns the number of bytes that it copied.
func readInto32(handle windows.Handle, address uint32, buffer []byte) (int, error) {
	return readInto64(handle, uint64(address), buffer)
}

// readInto64 copies the memory at address in the 64-bit process that handle
// opens into buffer and returns the number of bytes that it copied.
func readInto64(handle windows.Handle, address uint64, buffer []byte) (int, error) {
	if len(buffer) == 0 {
		return 0, nil
	}
	var read uintptr
	err := winapi.NtReadVirtualMemory(handle, uintptr(address), unsafe.Pointer(&buffer[0]), uintptr(len(buffer)), &read)
	return int(read), err
}
