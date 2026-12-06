//go:build windows

package process

import (
	"errors"
	"fmt"

	"golang.org/x/sys/windows"
)

// errProtectedProcess is the error of a request to change a handle of a
// process on which the system depends.
var errProtectedProcess = errors.New("the process is one that the system depends on")

// isProtectedPID reports whether Windows does not run without the process
// with the ID pid: the idle process and the System process.
func isProtectedPID(pid uint32) bool {
	return pid == 0 || pid == 4
}

// FileOwner is a process that holds a handle to a file.
type FileOwner struct {
	// PID is the process ID.
	PID uint32
	// Name is the file name of the executable of the process. It is empty
	// when the process has ended since its handle was found.
	Name string
	// Handle is the value of the handle in the process.
	Handle uint64
	// Access is the mask of the access rights that the handle grants.
	Access uint32
}

// FileOwners returns the processes that hold a handle to the file at path.
//
// The path can be the file's through any of its names: Windows reports every
// handle by the name that it keeps for the file. A process that the calling
// process may not open, among them the idle process and System, is left out.
func FileOwners(path string) ([]FileOwner, error) {
	entries, err := handleEntries()
	if err != nil {
		return nil, fmt.Errorf("find the owners of %s: %w", path, err)
	}
	names, err := processNames()
	if err != nil {
		return nil, err
	}
	target, err := identityOfPath(path)
	if err != nil {
		// No process holds a file that cannot be opened.
		return nil, nil
	}

	duplicator := newHandleDuplicator()
	defer duplicator.close()

	var owners []FileOwner
	for _, entry := range entries {
		pid := uint32(entry.UniqueProcessID)
		if isProtectedPID(pid) {
			continue
		}
		if duplicator.sameFile(pid, entry.HandleValue, target) {
			owners = append(owners, FileOwner{
				PID:    pid,
				Name:   names[pid],
				Handle: uint64(entry.HandleValue),
				Access: entry.GrantedAccess,
			})
		}
	}
	return owners, nil
}

// processNames returns the file name of the executable of every process by
// its process ID.
func processNames() (map[uint32]string, error) {
	entries, err := List()
	if err != nil {
		return nil, err
	}
	names := make(map[uint32]string, len(entries))
	for _, entry := range entries {
		names[entry.PID] = entry.Name
	}
	return names, nil
}

// handleDuplicator copies handles out of processes into the calling process.
// It opens each process only once.
type handleDuplicator struct {
	// sources maps a process ID to a handle with PROCESS_DUP_HANDLE, or to
	// zero when the process cannot be opened.
	sources map[uint32]windows.Handle
}

func newHandleDuplicator() *handleDuplicator {
	return &handleDuplicator{sources: make(map[uint32]windows.Handle)}
}

// close releases the handles of the processes.
func (d *handleDuplicator) close() {
	for _, source := range d.sources {
		if source != 0 {
			windows.CloseHandle(source)
		}
	}
}

// source returns a handle through which the handles of the process pid can
// be duplicated. It reports false when the process cannot be opened.
func (d *handleDuplicator) source(pid uint32) (windows.Handle, bool) {
	if source, ok := d.sources[pid]; ok {
		return source, source != 0
	}
	source, err := windows.OpenProcess(windows.PROCESS_DUP_HANDLE, false, pid)
	if err != nil {
		source = 0
	}
	d.sources[pid] = source
	return source, source != 0
}

// sameFile reports whether the handle with the value value that the process
// pid holds refers to the file with the identity target.
func (d *handleDuplicator) sameFile(pid uint32, value uintptr, target fileIdentity) bool {
	source, ok := d.source(pid)
	if !ok {
		return false
	}
	duplicate, err := duplicateHandle(source, value)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(duplicate)
	if kind, _ := windows.GetFileType(duplicate); kind != fileTypeDisk {
		return false
	}
	identity, err := identityOf(duplicate)
	return err == nil && identity == target
}

// CloseHandle closes the handle with the value value in the process.
//
// Closing a handle behind the back of a process can make it fail or end.
// FileOwners says which handles a process holds.
func (p *Process) CloseHandle(value uint64) error {
	if isProtectedPID(p.pid) {
		return fmt.Errorf("close handle %#x: %w", value, errProtectedProcess)
	}
	var copy windows.Handle
	err := p.withAccess(windows.PROCESS_DUP_HANDLE, func(source windows.Handle) error {
		// The option closes the handle in the process while the copy
		// comes into the calling process.
		return windows.DuplicateHandle(
			source,
			windows.Handle(value),
			windows.CurrentProcess(),
			&copy,
			0,
			false,
			windows.DUPLICATE_CLOSE_SOURCE,
		)
	})
	if err != nil {
		return fmt.Errorf("close handle %#x in process %d: %w", value, p.pid, err)
	}
	return windows.CloseHandle(copy)
}

// ForceCloseFile closes the handles to the file at path in every process
// that holds one, and returns the number of handles that it closed. It stops
// at a handle that it cannot close and reports its error.
//
// Closing a handle behind the back of a process can make it fail or end.
func ForceCloseFile(path string) (int, error) {
	owners, err := FileOwners(path)
	if err != nil {
		return 0, err
	}

	closed := 0
	for _, owner := range owners {
		err := closeHandleIn(owner.PID, owner.Handle)
		if err != nil {
			return closed, err
		}
		closed++
	}
	return closed, nil
}

// closeHandleIn closes the handle with the value value in the process pid.
func closeHandleIn(pid uint32, value uint64) error {
	p, err := Open(pid)
	if err != nil {
		return err
	}
	defer p.Close()
	return p.CloseHandle(value)
}
