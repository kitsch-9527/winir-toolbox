//go:build windows

package process

import (
	"fmt"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
	"golang.org/x/sys/windows"
)

// DumpFlag selects what a dump of a process contains. The flags combine with
// a bitwise OR.
type DumpFlag uint32

const (
	// DumpNormal takes the data that a debugger needs to identify the
	// modules of the process and the stacks of its threads.
	DumpNormal DumpFlag = 0
	// DumpWithFullMemory takes the whole memory of the process.
	DumpWithFullMemory DumpFlag = 0x00000002
	// DumpWithHandleData takes what Windows knows about the handles of the
	// process.
	DumpWithHandleData DumpFlag = 0x00000400
	// DumpWithUnloadedModules takes the modules that the process has
	// loaded and unloaded.
	DumpWithUnloadedModules DumpFlag = 0x00000080
	// DumpWithFullMemoryInfo takes the layout of the virtual memory of the
	// process.
	DumpWithFullMemoryInfo DumpFlag = 0x00000800
)

// Dump writes a dump of the process, with the content that flags select, to
// the file at path. It replaces a file that exists at path.
func (p *Process) Dump(path string, flags DumpFlag) error {
	pathPtr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return fmt.Errorf("dump process %d: %w", p.pid, err)
	}
	file, err := windows.CreateFile(
		pathPtr,
		windows.GENERIC_WRITE,
		0,
		nil,
		windows.CREATE_ALWAYS,
		windows.FILE_ATTRIBUTE_NORMAL,
		0,
	)
	if err != nil {
		return fmt.Errorf("dump process %d: create %s: %w", p.pid, path, err)
	}
	defer windows.CloseHandle(file)

	err = p.withAccess(readAccess, func(handle windows.Handle) error {
		return winapi.MiniDumpWriteDump(handle, p.pid, file, uint32(flags), 0, 0, 0)
	})
	if err != nil {
		return fmt.Errorf("dump process %d to %s: %w", p.pid, path, err)
	}
	return nil
}
