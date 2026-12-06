//go:build windows

package process

import (
	"fmt"
	"sync"
	"syscall"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
	"golang.org/x/sys/windows"
)

// Window is a top-level window.
type Window struct {
	// Handle is the handle of the window.
	Handle windows.HWND
	// Title is the text in the title bar of the window. It is empty for a
	// window without a title bar.
	Title string
	// ClassName is the name of the window class of the window, which the
	// application or Windows registers.
	ClassName string
	// Visible reports whether Windows shows the window.
	Visible bool
}

// Windows returns the top-level windows of the desktop of the calling
// process. A window that ends while the windows are listed has neither a
// title nor a class name in the result.
func Windows() ([]Window, error) {
	// EnumWindows calls the callback on the thread that calls it, so one
	// callback for every caller is enough when the callers take turns.
	// Windows keeps every callback that NewCallback compiles, so a new one
	// for every call would use them up.
	topLevelWindowsMu.Lock()
	defer topLevelWindowsMu.Unlock()
	topLevelWindows = nil
	if err := windows.EnumWindows(enumerateWindowsCallback, nil); err != nil {
		return nil, fmt.Errorf("enumerate windows: %w", err)
	}
	return topLevelWindows, nil
}

var (
	topLevelWindowsMu        sync.Mutex
	topLevelWindows          []Window
	enumerateWindowsCallback = syscall.NewCallback(appendWindow)
)

// appendWindow describes a window for the list that Windows returns. It
// reports true to have EnumWindows go on.
func appendWindow(handle uintptr, _ uintptr) uintptr {
	topLevelWindows = append(topLevelWindows, Window{
		Handle:    windows.HWND(handle),
		Title:     windowText(windows.HWND(handle)),
		ClassName: windowClass(windows.HWND(handle)),
		Visible:   windows.IsWindowVisible(windows.HWND(handle)),
	})
	return 1
}

// windowText returns the text in the title bar of the window.
func windowText(window windows.HWND) string {
	length, err := winapi.GetWindowTextLength(window)
	if err != nil {
		return ""
	}
	buffer := make([]uint16, length+1)
	_, _ = winapi.GetWindowText(window, &buffer[0], int32(len(buffer)))
	return windows.UTF16ToString(buffer)
}

// windowClass returns the name of the window class of the window.
func windowClass(window windows.HWND) string {
	// A class name has at most 256 characters.
	buffer := make([]uint16, 256)
	_, _ = windows.GetClassName(window, &buffer[0], int32(len(buffer)))
	return windows.UTF16ToString(buffer)
}
