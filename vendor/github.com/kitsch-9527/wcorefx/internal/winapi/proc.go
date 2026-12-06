//go:build windows

// Package winapi declares the procedures of the Windows API that the
// packages of this module call, and the structures that those procedures
// take. The declarations of syscall_windows.go become the typed wrappers of
// zsyscall_windows.go, and the procedures of the libraries that a version of
// Windows may lack go through Proc, which reports the absence as an error.
package winapi

import (
	"fmt"
	"sync"
	"syscall"
)

// Convention specifies how a Windows API returns errors.
type Convention int

const (
	ConvWin32       Convention = iota // r1 == 0 signals error, use GetLastError()
	ConvErrnoReturn                   // r1 is the error code (0 = success)
	ConvNTSTATUS                      // int32(r1) < 0 signals error
	ConvHandleRet                     // r1 == INVALID_HANDLE_VALUE (^uintptr(0)) signals error, use GetLastError()
)

// Proc wraps a procedure of a DLL that a version of Windows may not have.
// It defers loading the DLL until the first call, and it reports a missing
// DLL or export as an error, where the generated wrappers of
// zsyscall_windows.go panic: they call the address of the procedure, and a
// procedure that is absent has none.
type Proc struct {
	addr uintptr
	conv Convention

	// The procedure loads on the first call, which finds the library and
	// the procedure in it.
	dll     string
	name    string
	once    sync.Once
	loadErr error
	// The library stays loaded until the process ends, which is what the
	// process does with every library that it uses.
}

// NewProc creates a lazy-loading Proc. The underlying DLL is not loaded until
// the first Call or CallRet. conv defaults to ConvWin32 if omitted.
func NewProc(dll, name string, conv ...Convention) *Proc {
	p := &Proc{
		dll:  dll,
		name: name,
	}
	if len(conv) > 0 {
		p.conv = conv[0]
	}
	return p
}

// load performs the actual DLL loading once (via sync.Once).
// Subsequent calls return the cached result (success or error).
func (p *Proc) load() error {
	p.once.Do(func() {
		h, err := syscall.LoadLibrary(p.dll)
		if err != nil {
			p.loadErr = fmt.Errorf("LoadLibrary(%s): %w", p.dll, err)
			return
		}
		addr, err := syscall.GetProcAddress(h, p.name)
		if err != nil {
			syscall.FreeLibrary(h)
			p.loadErr = fmt.Errorf("GetProcAddress(%s!%s): %w", p.dll, p.name, err)
			return
		}
		p.addr = addr
	})
	return p.loadErr
}

// Call invokes the procedure with the given arguments.
//
// Pointer arguments are written as uintptr(unsafe.Pointer(&x)) directly in
// the argument list. The //go:uintptrescapes directive makes the compiler
// keep those objects on the heap and alive for the duration of the call,
// which is the mechanism golang.org/x/sys/windows relies on for Proc.Call.
// Without it a stack growth between the conversion and the syscall would
// leave the callee with a stale address.
//
//go:uintptrescapes
func (p *Proc) Call(args ...uintptr) error {
	_, err := p.call(args)
	return err
}

// CallRet invokes the procedure and returns the r1 value alongside the error.
// Use when the caller needs the return value (e.g. an EvtHandle).
// Pointer arguments follow the same rules as for Call.
//
//go:uintptrescapes
func (p *Proc) CallRet(args ...uintptr) (uintptr, error) {
	return p.call(args)
}

//go:noinline
func (p *Proc) call(args []uintptr) (uintptr, error) {
	if err := p.load(); err != nil {
		return 0, err
	}
	r1, _, e1 := syscall.SyscallN(p.addr, args...)
	switch p.conv {
	case ConvErrnoReturn:
		if r1 != 0 {
			return r1, syscall.Errno(r1)
		}
	case ConvNTSTATUS:
		if int32(r1) < 0 {
			return r1, syscall.Errno(r1)
		}
	case ConvHandleRet:
		if r1 == ^uintptr(0) {
			if e1 != 0 {
				return 0, e1
			}
			return 0, syscall.EINVAL
		}
	default: // ConvWin32
		if r1 == 0 {
			if e1 != 0 {
				return 0, e1
			}
			return 0, syscall.EINVAL
		}
	}
	return r1, nil
}
