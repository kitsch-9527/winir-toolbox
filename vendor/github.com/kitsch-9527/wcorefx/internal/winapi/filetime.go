//go:build windows

package winapi

import (
	"time"

	"golang.org/x/sys/windows"
)

// FiletimeToTime converts a FILETIME into a time in UTC. The zero FILETIME,
// which Windows reports for an event that has not happened, becomes the zero
// time.
func FiletimeToTime(ft windows.Filetime) time.Time {
	if ft.LowDateTime == 0 && ft.HighDateTime == 0 {
		return time.Time{}
	}
	return time.Unix(0, ft.Nanoseconds()).UTC()
}

// FiletimeWordsToTime converts a FILETIME that a record stores as two 32-bit
// words into a time in UTC. The zero FILETIME becomes the zero time.
func FiletimeWordsToTime(low, high uint32) time.Time {
	return FiletimeToTime(windows.Filetime{LowDateTime: low, HighDateTime: high})
}
