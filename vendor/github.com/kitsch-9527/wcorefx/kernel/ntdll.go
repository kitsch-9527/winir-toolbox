//go:build windows

package kernel

import (
	"errors"
	"unsafe"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
	"golang.org/x/sys/windows"
)

const (
	systemModuleInformation = 11
)

type systemModuleInfoEntry struct {
	Reserved1       [2]uint64
	ImageBase       uint64
	ImageSize       uint32
	Flags           uint32
	LoadCount       uint16
	LoadOrderIndex  uint16
	InitOrderIndex  uint16
	InitOrderOffset uint16
	FullPathName    [256]byte
}

type systemModuleInfo struct {
	ModulesCount uint32
	_            [4]byte
	Modules      [1]systemModuleInfoEntry
}

type objectDirectoryInformation struct {
	Name     winapi.UnicodeString
	TypeName winapi.UnicodeString
}

func ntQuerySystemInformation(infoClass uint32, buf unsafe.Pointer, bufSize uint32, returnLen *uint32) error {
	return windows.NtQuerySystemInformation(int32(infoClass), buf, bufSize, returnLen)
}

func ntQueryDirectoryObject(handle uintptr, buf unsafe.Pointer, bufSize uint32, retLength *uint32, context *uint32, returnSingleEntry, restartScan uint32) error {
	err := winapi.NtQueryDirectoryObject(
		windows.Handle(handle),
		buf,
		bufSize,
		returnSingleEntry != 0,
		restartScan != 0,
		context,
		retLength,
	)
	// STATUS_MORE_ENTRIES means that the buffer filled and that more
	// entries exist, which is not an error.
	if err != nil && !errors.Is(err, windows.STATUS_MORE_ENTRIES) {
		return err
	}
	return nil
}
