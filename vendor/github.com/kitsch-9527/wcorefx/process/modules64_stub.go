//go:build windows && !386

package process

import (
	"errors"

	"golang.org/x/sys/windows"
)

// A 64-bit process enumerates the modules of every process, so it does not
// need to follow the loader list.
func modules64(windows.Handle) ([]Module, error) {
	return nil, errors.New("only a 32-bit process needs the loader list")
}
