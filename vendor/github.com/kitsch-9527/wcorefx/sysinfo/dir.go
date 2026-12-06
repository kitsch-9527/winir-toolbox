//go:build windows

package sysinfo

import (
	"fmt"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
	"golang.org/x/sys/windows"
)

// WindowsDirectory returns the directory of the Windows installation, such
// as `C:\Windows`.
func WindowsDirectory() (string, error) {
	dir, err := windows.GetWindowsDirectory()
	if err != nil {
		return "", fmt.Errorf("query Windows directory: %w", err)
	}
	return dir, nil
}

// System32Directory returns the directory of the native system files, such
// as `C:\Windows\System32`.
//
// On 64-bit Windows, file access below the directory is redirected to
// SysWOW64Directory for a 32-bit process that has not disabled the
// redirection.
func System32Directory() (string, error) {
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		return "", fmt.Errorf("query system directory: %w", err)
	}
	return dir, nil
}

// SysWOW64Directory returns the directory of the 32-bit system files of a
// 64-bit Windows installation, such as `C:\Windows\SysWOW64`. It reports an
// error on 32-bit Windows.
func SysWOW64Directory() (string, error) {
	buffer := make([]uint16, windows.MAX_PATH)
	length, err := winapi.GetSystemWow64Directory(&buffer[0], windows.MAX_PATH)
	if err != nil {
		return "", fmt.Errorf("query SysWOW64 directory: %w", err)
	}
	if int(length) > len(buffer) {
		return "", fmt.Errorf("query SysWOW64 directory: path has %d characters, want at most %d", length, len(buffer))
	}
	return windows.UTF16ToString(buffer[:length]), nil
}
