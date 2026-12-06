//go:build windows

package file

import (
	"fmt"
	"strings"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
	"golang.org/x/sys/windows"
)

// NativePathToDOSPath converts a path in the namespace of the kernel, such
// as `\Device\HarddiskVolume2\Windows\notepad.exe`, into the path with the
// drive letter that refers to the same file, such as
// `C:\Windows\notepad.exe`. It reports an error when no drive letter refers
// to the device of the path.
//
// A path that already has a drive letter is returned unchanged, also in
// the forms `\SystemRoot\...` and `\??\C:\...` that Windows hands out.
func NativePathToDOSPath(nativePath string) (string, error) {
	if rest, ok := strings.CutPrefix(nativePath, `\??\`); ok {
		nativePath = rest
	}
	nativePath = winapi.ExpandSystemRoot(nativePath)
	if len(nativePath) >= 2 && nativePath[1] == ':' {
		return nativePath, nil
	}

	for drive := 'A'; drive <= 'Z'; drive++ {
		device, err := dosDevice(string(drive) + ":")
		if err != nil {
			// The drive letter is not in use or cannot be resolved.
			continue
		}
		if rest, ok := cutDevicePrefix(nativePath, device); ok {
			return string(drive) + ":" + rest, nil
		}
	}
	return "", fmt.Errorf("no DOS device refers to the device of %q", nativePath)
}

// dosDevice returns the first target of the DOS device name, such as
// `\Device\HarddiskVolume2` for "C:".
func dosDevice(name string) (string, error) {
	var buffer [windows.MAX_PATH + 1]uint16
	length, err := windows.QueryDosDevice(
		windows.StringToUTF16Ptr(name),
		&buffer[0],
		uint32(len(buffer)),
	)
	if err != nil {
		return "", fmt.Errorf("query DOS device %s: %w", name, err)
	}
	// The buffer holds several null-terminated targets; the first is the
	// one that resolves the drive letter.
	return windows.UTF16ToString(buffer[:length]), nil
}

// cutDevicePrefix reports whether path lies below the device directory
// device and returns the part of path below it.
func cutDevicePrefix(path, device string) (string, bool) {
	rest, ok := strings.CutPrefix(path, device)
	if !ok || (rest != "" && rest[0] != '\\') {
		return "", false
	}
	return rest, true
}
