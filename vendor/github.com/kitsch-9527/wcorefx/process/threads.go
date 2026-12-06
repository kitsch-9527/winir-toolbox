//go:build windows

package process

import (
	"errors"
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Thread is a thread of a process.
type Thread struct {
	// ID is the thread ID.
	ID uint32
	// BasePriority is the base priority of the thread.
	BasePriority int32
}

// Threads returns the threads of the process.
func (p *Process) Threads() ([]Thread, error) {
	// The snapshot lists the threads of every process.
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPTHREAD, 0)
	if err != nil {
		return nil, fmt.Errorf("create thread snapshot: %w", err)
	}
	defer windows.CloseHandle(snapshot)

	var entry windows.ThreadEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	if err := windows.Thread32First(snapshot, &entry); err != nil {
		return nil, fmt.Errorf("read thread snapshot: %w", err)
	}

	var threads []Thread
	for {
		if entry.OwnerProcessID == p.pid {
			threads = append(threads, Thread{ID: entry.ThreadID, BasePriority: entry.BasePri})
		}
		if err := windows.Thread32Next(snapshot, &entry); err != nil {
			if errors.Is(err, windows.ERROR_NO_MORE_FILES) {
				return threads, nil
			}
			return nil, fmt.Errorf("read thread snapshot: %w", err)
		}
	}
}
