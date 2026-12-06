//go:build windows

// Package kernel lists the drivers and the objects of the kernel of
// Windows.
package kernel

import (
	"github.com/kitsch-9527/wcorefx/internal/winapi"
)

func getDeviceDriverFileName(driver uintptr, filename *uint16, size uint32) error {
	_, err := winapi.GetDeviceDriverFileNameW(driver, filename, size)
	return err
}

func getDeviceDriverBaseName(driver uintptr, baseName *uint16, size uint32) error {
	_, err := winapi.GetDeviceDriverBaseNameW(driver, baseName, size)
	return err
}
