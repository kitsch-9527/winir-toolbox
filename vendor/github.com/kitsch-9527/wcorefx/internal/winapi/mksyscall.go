//go:build windows

package winapi

// The generator is pinned to the release of x/sys that emits SyscallN. The
// generator of the version that this module requires (v0.30.0) emits the
// Syscall, Syscall6 and Syscall9 functions instead, which Go deprecated in
// 1.18. SyscallN is available in Go 1.20, so the generated file builds with
// the toolchain of Windows XP. The pinned generator needs a newer toolchain
// than Go 1.20, but only a developer who regenerates the file runs it.
//go:generate env GOOS= GOARCH= go run golang.org/x/sys/windows/mkwinsyscall@v0.37.0 -output zsyscall_windows.go syscall_windows.go
