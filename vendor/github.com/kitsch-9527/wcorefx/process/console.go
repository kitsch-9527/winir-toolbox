//go:build windows

package process

import (
	"errors"
	"fmt"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
	"golang.org/x/sys/windows"
)

// IsConsoleLaunched reports whether a console launched the calling process.
// The process of a shell that runs in a console window, cmd.exe or Windows
// Terminal for example, shares its console with the shell. A process that a
// user starts from a shortcut, or that a service or a scheduler starts, has
// a console of its own or none.
func IsConsoleLaunched() (bool, error) {
	var processes [2]uint32
	count, err := winapi.GetConsoleProcessList(&processes[0], uint32(len(processes)))
	if err != nil {
		if errors.Is(err, windows.ERROR_INVALID_HANDLE) {
			// The process has no console.
			return false, nil
		}
		return false, fmt.Errorf("query the processes of the console: %w", err)
	}
	// A process has its console to itself unless another process is
	// attached to it. The count is the number of processes attached to the
	// console, also where they do not all fit into the list.
	return count > 1, nil
}
