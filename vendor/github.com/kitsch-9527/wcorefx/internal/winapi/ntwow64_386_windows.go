//go:build windows && 386

package winapi

import (
	"fmt"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The functions with which a 32-bit process reads a 64-bit process. They
// exist in the ntdll of 64-bit Windows alone, so a 32-bit Windows reports
// them as unsupported.

var (
	ntWow64Once               sync.Once
	procWow64QueryInformation *windows.LazyProc
	procWow64ReadMemory       *windows.LazyProc
	ntWow64Err                error
)

// loadNtWow64 finds the two functions of Wow64 once.
func loadNtWow64() error {
	ntWow64Once.Do(func() {
		ntdll := windows.NewLazySystemDLL("ntdll.dll")
		procWow64QueryInformation = ntdll.NewProc("NtWow64QueryInformationProcess64")
		procWow64ReadMemory = ntdll.NewProc("NtWow64ReadVirtualMemory64")
		if err := procWow64QueryInformation.Find(); err != nil {
			ntWow64Err = fmt.Errorf("%w: %v", ErrUnsupported, err)
			return
		}
		if err := procWow64ReadMemory.Find(); err != nil {
			ntWow64Err = fmt.Errorf("%w: %v", ErrUnsupported, err)
		}
	})
	return ntWow64Err
}

// ntStatus turns the status that an NT function returned into an error. A
// negative status reports a failure.
func ntStatus(status uintptr) error {
	if int32(status) < 0 {
		return windows.NTStatus(int32(status))
	}
	return nil
}

// NtWow64QueryInformationProcess64 asks about the 64-bit process that the
// handle opens.
func NtWow64QueryInformationProcess64(process Handle, class uint32, info unsafe.Pointer, length uint32, returned *uint32) error {
	if err := loadNtWow64(); err != nil {
		return err
	}
	status, _, _ := procWow64QueryInformation.Call(
		uintptr(process),
		uintptr(class),
		uintptr(info),
		uintptr(length),
		uintptr(unsafe.Pointer(returned)),
	)
	return ntStatus(status)
}

// NtWow64ReadVirtualMemory64 reads the memory of the 64-bit process that the
// handle opens into buffer.
func NtWow64ReadVirtualMemory64(process Handle, base uint64, buffer unsafe.Pointer, length uint64, read *uint64) error {
	if err := loadNtWow64(); err != nil {
		return err
	}
	// A 64-bit argument travels as a pair of 32-bit words on 32-bit Windows.
	status, _, _ := procWow64ReadMemory.Call(
		uintptr(process),
		uintptr(base&0xffffffff), uintptr(base>>32),
		uintptr(buffer),
		uintptr(length&0xffffffff), uintptr(length>>32),
		uintptr(unsafe.Pointer(read)),
	)
	return ntStatus(status)
}
