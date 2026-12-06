//go:build windows

// Package sysinfo reports the Windows system it runs on: the version of
// Windows, the processor, the memory, the drives, the directories of the
// installation, the names of the computer and the user, and the time the
// system was started.
//
// Each query is one call that returns a Go value. A query that can fail
// returns an error as well:
//
//	version, err := sysinfo.OSVersion()
//	cpu, err := sysinfo.CPU()
//	memory, err := sysinfo.Memory()
//
// The package reads the registry only for information that Windows does not
// expose through a system call, such as the product name of the
// installation.
package sysinfo
