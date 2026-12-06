//go:build windows

package process

import (
	"errors"
	"fmt"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Entry is a process as List reports it.
type Entry struct {
	// PID is the process ID.
	PID uint32
	// ParentPID is the ID of the process that created the process. The ID
	// can belong to a different process by now: Windows reuses IDs, and
	// the parent may have ended.
	ParentPID uint32
	// Name is the file name of the executable, such as "notepad.exe".
	Name string
	// ThreadCount is the number of threads of the process.
	ThreadCount uint32
}

// List returns every process of the system, including the processes of other
// sessions and of other accounts.
func List() ([]Entry, error) {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, fmt.Errorf("create process snapshot: %w", err)
	}
	defer windows.CloseHandle(snapshot)

	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	if err := windows.Process32First(snapshot, &entry); err != nil {
		return nil, fmt.Errorf("read process snapshot: %w", err)
	}

	entries := make([]Entry, 0, 256)
	for {
		entries = append(entries, Entry{
			PID:         entry.ProcessID,
			ParentPID:   entry.ParentProcessID,
			Name:        windows.UTF16ToString(entry.ExeFile[:]),
			ThreadCount: entry.Threads,
		})
		if err := windows.Process32Next(snapshot, &entry); err != nil {
			if errors.Is(err, windows.ERROR_NO_MORE_FILES) {
				return entries, nil
			}
			return nil, fmt.Errorf("read process snapshot: %w", err)
		}
	}
}

// Find returns the processes whose executable file name contains name,
// without regard to the case. Find("note") returns notepad.exe.
func Find(name string) ([]Entry, error) {
	entries, err := List()
	if err != nil {
		return nil, err
	}

	var found []Entry
	for _, entry := range entries {
		if strings.Contains(strings.ToLower(entry.Name), strings.ToLower(name)) {
			found = append(found, entry)
		}
	}
	return found, nil
}

// FindByPath returns the IDs of the processes whose executable file is path,
// which can name the file through a short name, another case or a link. It
// opens every process, so processes that Open cannot open, among them the
// idle process and System, are not found.
func FindByPath(path string) ([]uint32, error) {
	target, err := identityOfPath(path)
	if err != nil {
		// No process runs a file that cannot be opened.
		return nil, nil
	}
	entries, err := List()
	if err != nil {
		return nil, err
	}

	var pids []uint32
	for _, entry := range entries {
		if entry.PID == 0 {
			continue
		}
		p, err := Open(entry.PID)
		if err != nil {
			continue
		}
		imagePath, err := p.Path()
		p.Close()
		if err != nil {
			continue
		}
		// Windows reports the image of a process under the name that the
		// process was started with, which can be a short one.
		if image, err := identityOfPath(imagePath); err == nil && image == target {
			pids = append(pids, entry.PID)
		}
	}
	return pids, nil
}
