//go:build windows

package sysinfo

import (
	"errors"
	"fmt"
	"unsafe"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
	"golang.org/x/sys/windows"
)

// NetBIOSName returns the NetBIOS name of the computer. It has at most 15
// characters and can differ from the host name that os.Hostname returns.
func NetBIOSName() (string, error) {
	buffer := make([]uint16, windows.MAX_COMPUTERNAME_LENGTH+1)
	size := uint32(len(buffer))
	if err := windows.GetComputerName(&buffer[0], &size); err != nil {
		return "", fmt.Errorf("query computer name: %w", err)
	}
	return windows.UTF16ToString(buffer[:size]), nil
}

// UserName returns the name of the user in whose account the process runs,
// in the form "DOMAIN\\user".
func UserName() (string, error) {
	return userName(windows.NameSamCompatible)
}

// CurrentSession selects the session of the calling process.
const CurrentSession uint32 = ^uint32(0) // WTS_CURRENT_SESSION

// SessionUserName returns the name of the user that is logged on to the
// session with the ID sessionID. CurrentSession selects the session of the
// calling process. It reports an error when no user is logged on to the
// session.
func SessionUserName(sessionID uint32) (string, error) {
	var name *uint16
	var size uint32
	err := winapi.WTSQuerySessionInformation(wtsCurrentServer, sessionID, wtsUserName, &name, &size)
	if err != nil {
		return "", fmt.Errorf("query user of session %d: %w", sessionID, err)
	}
	defer windows.WTSFreeMemory(uintptr(unsafe.Pointer(name)))
	return windows.UTF16PtrToString(name), nil
}

// LocaleName returns the name of the locale of the system, such as "en-US"
// or "zh-CN".
func LocaleName() (string, error) {
	buffer := make([]uint16, localeNameMaxLength)
	length, err := winapi.GetSystemDefaultLocaleName(&buffer[0], localeNameMaxLength)
	if err != nil {
		return "", fmt.Errorf("query system locale: %w", err)
	}
	return windows.UTF16ToString(buffer[:length]), nil
}

// userName returns the name of the current user in the given
// EXTENDED_NAME_FORMAT format.
func userName(format uint32) (string, error) {
	var size uint32
	if err := windows.GetUserNameEx(format, nil, &size); err != nil && !errors.Is(err, windows.ERROR_MORE_DATA) {
		return "", fmt.Errorf("query length of user name: %w", err)
	}
	if size == 0 {
		return "", fmt.Errorf("query user name: the user has no name in this format")
	}
	buffer := make([]uint16, size)
	if err := windows.GetUserNameEx(format, &buffer[0], &size); err != nil {
		return "", fmt.Errorf("query user name: %w", err)
	}
	return windows.UTF16ToString(buffer[:size]), nil
}

const (
	// localeNameMaxLength is LOCALE_NAME_MAX_LENGTH.
	localeNameMaxLength = 85
	// wtsCurrentServer selects the computer of the calling process.
	wtsCurrentServer = 0 // WTS_CURRENT_SERVER_HANDLE
	// wtsUserName selects the user name of a session.
	wtsUserName = 5 // WTS_INFO_CLASS
)
