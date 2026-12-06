//go:build windows

package file

import "github.com/kitsch-9527/wcorefx/internal/winapi"

// NormalizePath replaces \System32\ with \Sysnative\ when the
// current process runs under WoW64, to bypass FS redirection.
// On 32-bit systems the path is returned unchanged.
func NormalizePath(path string) string {
	return winapi.NormalizeSystemPath(path)
}

// normalizePath is the internal alias used by fs package functions
// to transparently normalize System32 paths before file operations.
func normalizePath(path string) string {
	return NormalizePath(path)
}
