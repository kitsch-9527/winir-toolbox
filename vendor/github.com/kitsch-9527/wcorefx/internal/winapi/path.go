//go:build windows

package winapi

import (
	"strings"

	"golang.org/x/sys/windows"
)

// ExpandSystemRoot replaces a leading \SystemRoot prefix in path with the
// actual Windows directory. Returns the original path if the lookup fails.
func ExpandSystemRoot(path string) string {
	const sysroot = `\SystemRoot`
	if !strings.HasPrefix(path, sysroot) {
		return path
	}
	winDir, err := windows.GetWindowsDirectory()
	if err != nil {
		return path
	}
	return strings.Replace(path, sysroot, winDir, 1)
}
