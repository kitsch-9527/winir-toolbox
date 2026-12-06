//go:build windows

package winapi

import (
	"strings"

	"golang.org/x/sys/windows"
)

// IsWow64 checks whether the current process is running under WoW64
// (32-bit process on 64-bit Windows).
func IsWow64() bool {
	var isWow64 bool
	if err := windows.IsWow64Process(windows.CurrentProcess(), &isWow64); err != nil {
		return false
	}
	return isWow64
}

// NormalizeSystemPath replaces \System32\ with \Sysnative\ when the
// current process runs under WoW64, to bypass FS redirection.
// On 32-bit systems the path is returned unchanged.
func NormalizeSystemPath(path string) string {
	if !IsWow64() {
		return path
	}
	return replaceSystem32(path)
}

// replaceSystem32 is a case-insensitive replacement of \System32\ with
// \Sysnative\, operating on all occurrences in the path.
func replaceSystem32(path string) string {
	const (
		oldUpper = `\SYSTEM32\`
		oldLen   = len(oldUpper) // == len(`\System32\`) == len(`\system32\`)
		newStr   = `\Sysnative\`
	)
	// Fast path: no match at all
	upper := strings.ToUpper(path)
	idx := strings.Index(upper, oldUpper)
	if idx < 0 {
		return path
	}
	// Build result, replacing all occurrences
	var b strings.Builder
	b.Grow(len(path) + (len(newStr) - oldLen))
	start := 0
	for idx >= 0 {
		b.WriteString(path[start:idx])
		b.WriteString(newStr)
		start = idx + oldLen
		idx = strings.Index(upper[start:], oldUpper)
		if idx >= 0 {
			idx += start
		}
	}
	b.WriteString(path[start:])
	return b.String()
}
