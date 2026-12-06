//go:build windows

package evtx

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
	"golang.org/x/sys/windows"
)

// ClassicExportLog exports events from a channel to a .evtx file using the
// classic Event Logging API (BackupEventLogW). Unlike EvtExportLog from wevtapi,
// this function is reliable across all Windows versions and doesn't require
// a structured XML query.
//
// Advantages over EvtExportLog:
//   - Works consistently on all Windows versions
//   - No query XML parsing issues
//   - Backed by the classic advapi32 event API
//
// Limitations:
//   - No time filtering (exports all events in the channel)
//   - The channel name isn't validated (unknown channels fall back to Application)
//
// channel    - Event log channel name (e.g., "System", "Application", "Security")
// targetPath - Output .evtx file path
func ClassicExportLog(channel, targetPath string) error {
	if dir := filepath.Dir(targetPath); dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("create output dir: %w", err)
		}
	}

	chPtr, err := windows.UTF16PtrFromString(channel)
	if err != nil {
		return fmt.Errorf("UTF16PtrFromString(%q): %w", channel, err)
	}
	targetPtr, err := windows.UTF16PtrFromString(targetPath)
	if err != nil {
		return fmt.Errorf("UTF16PtrFromString(%q): %w", targetPath, err)
	}

	handle, err := winapi.OpenEventLog(nil, chPtr)
	if err != nil {
		return fmt.Errorf("OpenEventLogW(%q): %w", channel, err)
	}
	defer func() {
		if handle != 0 {
			_ = winapi.CloseEventLog(handle)
		}
	}()

	if err := winapi.BackupEventLog(handle, targetPtr); err != nil {
		return fmt.Errorf("BackupEventLogW(%q -> %q): %w", channel, targetPath, err)
	}

	return nil
}
