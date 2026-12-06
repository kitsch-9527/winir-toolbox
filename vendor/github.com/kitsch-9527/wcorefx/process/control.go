//go:build windows

package process

import (
	"fmt"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
	"golang.org/x/sys/windows"
)

// Suspend stops the threads of the process until Resume continues them.
// Windows Vista introduced the call that Suspend makes.
func (p *Process) Suspend() error {
	err := p.withAccess(windows.PROCESS_SUSPEND_RESUME, func(handle windows.Handle) error {
		return winapi.NtSuspendProcess(handle)
	})
	if err != nil {
		return fmt.Errorf("suspend process %d: %w", p.pid, err)
	}
	return nil
}

// Resume continues the threads of a process that Suspend stopped. Windows
// Vista introduced the call that Resume makes.
func (p *Process) Resume() error {
	err := p.withAccess(windows.PROCESS_SUSPEND_RESUME, func(handle windows.Handle) error {
		return winapi.NtResumeProcess(handle)
	})
	if err != nil {
		return fmt.Errorf("resume process %d: %w", p.pid, err)
	}
	return nil
}

// Terminate ends the process. exitCode is the code that the process then
// reports to whoever waits for it.
//
// Terminate does not let the process save its data or release what it holds,
// and it ends every thread at once.
func (p *Process) Terminate(exitCode uint32) error {
	err := p.withAccess(windows.PROCESS_TERMINATE, func(handle windows.Handle) error {
		return windows.TerminateProcess(handle, exitCode)
	})
	if err != nil {
		return fmt.Errorf("terminate process %d: %w", p.pid, err)
	}
	return nil
}

// Kill ends the process with the exit code 1.
func (p *Process) Kill() error {
	return p.Terminate(1)
}
