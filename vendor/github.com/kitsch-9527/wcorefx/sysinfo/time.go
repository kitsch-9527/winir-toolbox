//go:build windows

package sysinfo

import (
	"time"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
)

// Uptime returns the time that has passed since the system was started.
//
// Windows versions before Vista do not provide GetTickCount64. There the
// uptime is read from GetTickCount and is wrong once the system has run for
// more than 49.7 days.
func Uptime() (time.Duration, error) {
	ticks, err := winapi.GetTickCount64()
	if err != nil {
		// Windows XP has no GetTickCount64, and GetTickCount wraps around
		// after 49.7 days there.
		ticks = uint64(winapi.GetTickCount())
	}
	return time.Duration(ticks) * time.Millisecond, nil
}

// BootTime returns the time at which the system was started. It is the
// current time less the uptime, so it moves with later changes of the
// system clock.
func BootTime() (time.Time, error) {
	uptime, err := Uptime()
	if err != nil {
		return time.Time{}, err
	}
	return time.Now().Add(-uptime), nil
}
