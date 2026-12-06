//go:build windows

package sysinfo

import (
	"fmt"

	"github.com/kitsch-9527/wcorefx/security"
	"golang.org/x/sys/windows"
)

// shutdownPrivilege is the privilege that ExitWindowsEx requires.
const shutdownPrivilege = "SeShutdownPrivilege"

// Reboot ends the sessions of all users and restarts Windows.
//
// ExitWindowsEx requires the shutdown privilege, which an account without
// administrator rights does not hold. Callers should announce the restart to
// the user before calling Reboot.
func Reboot() error {
	return exitWindows(windows.EWX_REBOOT)
}

// Poweroff ends the sessions of all users and turns the computer off.
//
// ExitWindowsEx requires the shutdown privilege, which an account without
// administrator rights does not hold.
func Poweroff() error {
	return exitWindows(windows.EWX_POWEROFF)
}

// exitWindows ends the session of the calling process and performs the
// action that flags select, logging the event as a planned one.
func exitWindows(flags uint32) error {
	if err := security.EnablePrivilege(shutdownPrivilege); err != nil {
		return err
	}
	// The reason is recorded in the event log as a planned shutdown.
	reason := uint32(windows.SHTDN_REASON_FLAG_PLANNED | windows.SHTDN_REASON_MAJOR_OTHER)
	if err := windows.ExitWindowsEx(flags, reason); err != nil {
		return fmt.Errorf("exit Windows with flags %#x: %w", flags, err)
	}
	return nil
}
