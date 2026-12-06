//go:build windows

package kernel

import (
	"errors"
	"fmt"
	"strings"
	"syscall"
	"unsafe"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
	"golang.org/x/sys/windows"
)

const maxPath = 260
const ptrSize = uint32(unsafe.Sizeof(uintptr(0)))

// DriverList returns all loaded device driver base addresses.
func DriverList() ([]uintptr, error) {
	if ptrSize == 0 {
		return nil, fmt.Errorf("invalid pointer size: %d", ptrSize)
	}
	// The first call asks for the size of the list.
	var needed uint32
	err := winapi.EnumDeviceDrivers(nil, 0, &needed)
	if err != nil && !winapi.IsErrInsufficientBuffer(err) && !errors.Is(err, windows.ERROR_INSUFFICIENT_BUFFER) {
		return nil, fmt.Errorf("query the drivers: %w", err)
	}
	if needed == 0 {
		return nil, errors.New("the kernel reports no driver")
	}

	drivers := make([]uintptr, needed/ptrSize)
	if err := winapi.EnumDeviceDrivers(&drivers[0], needed, &needed); err != nil {
		return nil, fmt.Errorf("query the drivers: %w", err)
	}
	return drivers[:needed/ptrSize], nil
}

// DriverPath returns the file path for the given driver base address.
func DriverPath(driver uintptr) (string, error) {
	var lpFilename [maxPath + 1]uint16
	err := getDeviceDriverFileName(driver, &lpFilename[0], uint32(len(lpFilename)))
	if err != nil {
		return "", fmt.Errorf("GetDeviceDriverFileName failed: %w", err)
	}
	path := windows.UTF16ToString(lpFilename[:])

	path = winapi.ExpandSystemRoot(path)
	path = strings.ReplaceAll(path, `\??\`, "")
	return path, nil
}

// DriverName returns the file name for the given driver base address.
func DriverName(driver uintptr) (string, error) {
	var lpName [maxPath + 1]uint16
	err := getDeviceDriverBaseName(driver, &lpName[0], uint32(len(lpName)))
	if err != nil {
		return "", fmt.Errorf("GetDeviceDriverBaseName failed: %w", err)
	}
	return windows.UTF16ToString(lpName[:]), nil
}

// KernelModuleInfo represents a loaded kernel module.
type KernelModuleInfo struct {
	Name      string
	Path      string
	ImageBase uint64
	ImageSize uint32
}

// Modules returns the modules that the kernel has loaded.
func Modules() ([]KernelModuleInfo, error) {
	var returnLen uint32
	err := ntQuerySystemInformation(systemModuleInformation, nil, 0, &returnLen)
	if err != nil && err != windows.ERROR_INSUFFICIENT_BUFFER && err != syscall.Errno(0xC0000004) {
		_ = err
	}

	buf := make([]byte, returnLen)
	err = ntQuerySystemInformation(systemModuleInformation, unsafe.Pointer(&buf[0]), returnLen, &returnLen)
	if err != nil {
		return nil, fmt.Errorf("NtQuerySystemInformation failed: %w", err)
	}

	info := (*systemModuleInfo)(unsafe.Pointer(&buf[0]))
	count := info.ModulesCount
	entries := unsafe.Slice(&info.Modules[0], count)

	modules := make([]KernelModuleInfo, 0, count)
	for _, e := range entries {
		path := windows.UTF16ToString((*[128]uint16)(unsafe.Pointer(&e.FullPathName[0]))[:])
		name := path
		if lastSlash := strings.LastIndex(path, `\`); lastSlash >= 0 {
			name = path[lastSlash+1:]
		}
		modules = append(modules, KernelModuleInfo{
			Name:      name,
			Path:      path,
			ImageBase: e.ImageBase,
			ImageSize: e.ImageSize,
		})
	}
	return modules, nil
}

// ObjectEntry represents an entry in an NT object directory.
type ObjectEntry struct {
	Name     string
	TypeName string
}

// ObjectDirectory enumerates entries in the specified NT object directory.
func ObjectDirectory(objectName string) ([]ObjectEntry, error) {
	oa := winapi.ObjectAttributes{}
	nameUTF16, err := syscall.UTF16PtrFromString(objectName)
	if err != nil {
		return nil, fmt.Errorf("invalid object directory name: %w", err)
	}
	oa.Length = uint32(unsafe.Sizeof(oa))
	oa.ObjectName = &winapi.UnicodeString{
		Buffer:        nameUTF16,
		Length:        uint16(len(objectName) * 2),
		MaximumLength: uint16((len(objectName) + 1) * 2),
	}
	oa.Attributes = 0x40 // OBJ_CASE_INSENSITIVE

	var handle windows.Handle
	if err := winapi.NtOpenDirectoryObject(
		&handle,
		0x0003, // DIRECTORY_QUERY | DIRECTORY_TRAVERSE
		&oa,
	); err != nil {
		return nil, fmt.Errorf("open the object directory %s: %w", objectName, err)
	}
	defer windows.CloseHandle(handle)

	var entries []ObjectEntry
	var context uint32
	// The buffer holds 64-bit words, so that Windows finds the structures
	// that it writes into it aligned.
	buf := make([]uint64, 1024)

	for {
		var returnLen uint32
		restartScan := uint32(0)
		if context == 0 {
			restartScan = 1
		}
		err := ntQueryDirectoryObject(uintptr(handle), unsafe.Pointer(&buf[0]), uint32(len(buf)*8), &returnLen, &context, 1, restartScan)
		if errors.Is(err, windows.STATUS_NO_MORE_ENTRIES) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read the object directory %s: %w", objectName, err)
		}
		if returnLen == 0 {
			break
		}

		de := (*objectDirectoryInformation)(unsafe.Pointer(&buf[0]))
		name := ""
		typeName := ""
		if de.Name.Buffer != nil {
			name = windows.UTF16ToString(unsafe.Slice(de.Name.Buffer, de.Name.Length/2))
		}
		if de.TypeName.Buffer != nil {
			typeName = windows.UTF16ToString(unsafe.Slice(de.TypeName.Buffer, de.TypeName.Length/2))
		}
		entries = append(entries, ObjectEntry{Name: name, TypeName: typeName})
	}

	return entries, nil
}

// Devices enumerates the \Device\ directory.
func Devices() ([]ObjectEntry, error) {
	return ObjectDirectory(`\Device`)
}
