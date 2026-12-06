//go:build windows

// Package process lists the running processes of Windows, queries them and
// controls them.
//
// Open returns a Process for a process ID. Its methods query and control the
// process through a handle that Close releases:
//
//	p, err := process.Open(pid)
//	if err != nil {
//		return err
//	}
//	defer p.Close()
//	path, err := p.Path()
//
// List and Stats report every process, also those that Open cannot open,
// such as protected system processes.
package process

import (
	"errors"
	"fmt"
	"io/fs"
	"sync"
	"unsafe"

	"github.com/kitsch-9527/wcorefx/security"
	"github.com/kitsch-9527/wcorefx/sysinfo"
	"golang.org/x/sys/windows"
)

// Process is a running process.
//
// A Process holds a handle to the process until Close releases it. A method
// that needs rights beyond the query right opens a second handle for the
// time of the call.
//
// Opening the process of another account, a system service in particular,
// takes an account with administrator rights and SeDebugPrivilege enabled,
// which security.EnableDebugPrivilege does.
type Process struct {
	pid    uint32
	handle windows.Handle
}

// ErrUnsupported reports that the version of Windows does not have what a
// call needs.
var ErrUnsupported = errors.New("not supported on this version of Windows")

// NotExistError is the error that Open reports for an ID that names no
// process. It matches fs.ErrNotExist.
type NotExistError struct {
	PID uint32
}

func (e NotExistError) Error() string {
	return fmt.Sprintf("process %d does not exist", e.PID)
}

// Is reports whether target is fs.ErrNotExist.
func (NotExistError) Is(target error) bool {
	return target == fs.ErrNotExist
}

// Open returns the process with the ID pid.
//
// Windows keeps the ID of a process until the last handle to it is closed,
// so Open also succeeds for a process that has ended while a handle to it is
// still open. Exited tells the two apart.
func Open(pid uint32) (*Process, error) {
	// The idle process has an ID but no object that could be opened.
	if pid == 0 {
		return nil, NotExistError{PID: pid}
	}
	handle, err := windows.OpenProcess(queryAccess(), false, pid)
	if err != nil {
		if errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
			return nil, NotExistError{PID: pid}
		}
		return nil, fmt.Errorf("open process %d: %w", pid, err)
	}
	return &Process{pid: pid, handle: handle}, nil
}

var queryAccessOnce struct {
	sync.Once
	right uint32
}

// queryAccess is the access right that the handle of a Process carries.
func queryAccess() uint32 {
	queryAccessOnce.Do(func() {
		// Exited waits on the handle, which needs SYNCHRONIZE.
		queryAccessOnce.right = windows.PROCESS_QUERY_LIMITED_INFORMATION | windows.SYNCHRONIZE
		// Windows XP does not have the limited query right.
		if version, err := sysinfo.OSVersion(); err != nil || !version.AtLeast(6, 0, 0) {
			queryAccessOnce.right = windows.PROCESS_QUERY_INFORMATION | windows.SYNCHRONIZE
		}
	})
	return queryAccessOnce.right
}

// PID returns the process ID.
func (p *Process) PID() uint32 {
	return p.pid
}

// Close releases the handle to the process. It does not end the process.
func (p *Process) Close() error {
	if p.handle == 0 {
		return nil
	}
	handle := p.handle
	p.handle = 0
	if err := windows.CloseHandle(handle); err != nil {
		return fmt.Errorf("close handle of process %d: %w", p.pid, err)
	}
	return nil
}

// withAccess opens a second handle to the process with the access rights
// access and calls query with it.
func (p *Process) withAccess(access uint32, query func(windows.Handle) error) error {
	handle, err := windows.OpenProcess(access, false, p.pid)
	if err != nil {
		return fmt.Errorf("open process %d: %w", p.pid, err)
	}
	defer windows.CloseHandle(handle)
	return query(handle)
}

// Exited reports whether the process has ended.
func (p *Process) Exited() (bool, error) {
	event, err := windows.WaitForSingleObject(p.handle, 0)
	if err != nil {
		return false, fmt.Errorf("wait for process %d: %w", p.pid, err)
	}
	return event == windows.WAIT_OBJECT_0, nil
}

// ParentID returns the ID of the process that created the process. The ID
// can belong to a different process by now: Windows reuses IDs, and the
// parent may have ended.
func (p *Process) ParentID() (uint32, error) {
	var info windows.PROCESS_BASIC_INFORMATION
	err := windows.NtQueryInformationProcess(
		p.handle,
		windows.ProcessBasicInformation,
		unsafe.Pointer(&info),
		uint32(unsafe.Sizeof(info)),
		nil,
	)
	if err != nil {
		return 0, fmt.Errorf("query process %d: %w", p.pid, err)
	}
	return uint32(info.InheritedFromUniqueProcessId), nil
}

// SessionID returns the ID of the session that the process runs in.
func (p *Process) SessionID() (uint32, error) {
	var sessionID uint32
	if err := windows.ProcessIdToSessionId(p.pid, &sessionID); err != nil {
		return 0, fmt.Errorf("query session of process %d: %w", p.pid, err)
	}
	return sessionID, nil
}

// Path returns the path of the executable file of the process.
func (p *Process) Path() (string, error) {
	// Windows Vista and later answer the query for a handle with the query
	// right alone.
	path, err := fullPathName(p.handle)
	if err == nil {
		return path, nil
	}
	// Windows XP has no QueryFullProcessImageName. There the path comes
	// from the module enumeration, which needs the right to read memory.
	if !errors.Is(err, windows.ERROR_PROC_NOT_FOUND) && !errors.Is(err, windows.ERROR_MOD_NOT_FOUND) {
		return "", fmt.Errorf("query image path of process %d: %w", p.pid, err)
	}
	err = p.withAccess(windows.PROCESS_QUERY_INFORMATION|windows.PROCESS_VM_READ, func(handle windows.Handle) error {
		path, err = imageNameByEnumeration(handle)
		return err
	})
	if err != nil {
		return "", fmt.Errorf("query image path of process %d: %w", p.pid, err)
	}
	return path, nil
}

// fullPathName returns the Win32 path of the executable of the process that
// handle opens, as QueryFullProcessImageName reports it.
func fullPathName(handle windows.Handle) (string, error) {
	buffer := make([]uint16, windows.MAX_PATH)
	for {
		size := uint32(len(buffer))
		err := windows.QueryFullProcessImageName(
			handle,
			0, // a Win32 path, not an NT path
			&buffer[0],
			&size,
		)
		if !errors.Is(err, windows.ERROR_INSUFFICIENT_BUFFER) {
			if err != nil {
				return "", err
			}
			return windows.UTF16ToString(buffer[:size]), nil
		}
		// The path does not fit, and size is the length that it needs.
		if int(size) <= len(buffer) {
			return "", fmt.Errorf("query image path: the path does not fit into %d characters", size)
		}
		buffer = make([]uint16, size)
	}
}

// imageNameByEnumeration returns the path of the executable as
// GetModuleFileNameEx reports it for the process that handle opens.
func imageNameByEnumeration(handle windows.Handle) (string, error) {
	// The buffer is larger than MAX_PATH so that a long path is not cut
	// off.
	buffer := make([]uint16, 4*windows.MAX_PATH)
	if err := windows.GetModuleFileNameEx(handle, 0, &buffer[0], uint32(len(buffer))); err != nil {
		return "", err
	}
	return windows.UTF16ToString(buffer), nil
}

// User returns the account in which the process runs.
func (p *Process) User() (security.Account, error) {
	var token windows.Token
	if err := windows.OpenProcessToken(p.handle, windows.TOKEN_QUERY, &token); err != nil {
		return security.Account{}, fmt.Errorf("open token of process %d: %w", p.pid, err)
	}
	defer token.Close()

	account, err := security.TokenUser(token)
	if err != nil {
		return security.Account{}, fmt.Errorf("user of process %d: %w", p.pid, err)
	}
	return account, nil
}

// isWow64 reports whether the process that handle opens is a 32-bit process
// on 64-bit Windows.
func isWow64(handle windows.Handle) (bool, error) {
	if !sysinfo.Is64Bit() {
		return false, nil
	}
	// The class reports the address of the 64-bit process environment
	// block, which only a process under WoW64 has.
	var peb uintptr
	err := windows.NtQueryInformationProcess(
		handle,
		windows.ProcessWow64Information,
		unsafe.Pointer(&peb),
		uint32(unsafe.Sizeof(peb)),
		nil,
	)
	if err != nil {
		return false, err
	}
	return peb != 0, nil
}

// Is64Bit reports whether the process is a 64-bit process. Every process is
// 32-bit on 32-bit Windows.
func (p *Process) Is64Bit() (bool, error) {
	wow64, err := isWow64(p.handle)
	if err != nil {
		return false, fmt.Errorf("query process %d: %w", p.pid, err)
	}
	return !wow64, nil
}

// PriorityClass is the priority class of a process. It sets the base
// priority of the threads of the process.
type PriorityClass uint32

const (
	PriorityIdle        PriorityClass = windows.IDLE_PRIORITY_CLASS
	PriorityBelowNormal PriorityClass = windows.BELOW_NORMAL_PRIORITY_CLASS
	PriorityNormal      PriorityClass = windows.NORMAL_PRIORITY_CLASS
	PriorityAboveNormal PriorityClass = windows.ABOVE_NORMAL_PRIORITY_CLASS
	PriorityHigh        PriorityClass = windows.HIGH_PRIORITY_CLASS
	PriorityRealtime    PriorityClass = windows.REALTIME_PRIORITY_CLASS
)

// String returns the name of the priority class.
func (c PriorityClass) String() string {
	switch c {
	case PriorityIdle:
		return "idle"
	case PriorityBelowNormal:
		return "below normal"
	case PriorityNormal:
		return "normal"
	case PriorityAboveNormal:
		return "above normal"
	case PriorityHigh:
		return "high"
	case PriorityRealtime:
		return "realtime"
	}
	return fmt.Sprintf("PriorityClass(%d)", uint32(c))
}

// PriorityClass returns the priority class of the process.
func (p *Process) PriorityClass() (PriorityClass, error) {
	class, err := windows.GetPriorityClass(p.handle)
	if err != nil {
		return 0, fmt.Errorf("query priority class of process %d: %w", p.pid, err)
	}
	return PriorityClass(class), nil
}

// ProtectionType is the extent to which Windows protects a process.
type ProtectionType uint8

const (
	// ProtectionNone is a process that every process with the right access
	// may open.
	ProtectionNone ProtectionType = 0
	// ProtectionLight lets only processes that Windows or an antimalware
	// product signed open the process, except for a limited set of
	// queries.
	ProtectionLight ProtectionType = 1
	// ProtectionFull lets only processes that Windows signed open the
	// process, except for a limited set of queries.
	ProtectionFull ProtectionType = 2
)

// ProtectionSigner is the kind of signature that a process must have to
// open a protected process.
type ProtectionSigner uint8

const (
	SignerNone         ProtectionSigner = 0
	SignerAuthenticode ProtectionSigner = 1
	SignerCodeGen      ProtectionSigner = 2
	SignerAntimalware  ProtectionSigner = 3
	SignerLsa          ProtectionSigner = 4
	SignerWindows      ProtectionSigner = 5
	SignerWinTcb       ProtectionSigner = 6
	SignerWinSystem    ProtectionSigner = 7
	SignerApp          ProtectionSigner = 8
)

// String returns the name of the signer kind.
func (s ProtectionSigner) String() string {
	switch s {
	case SignerNone:
		return "none"
	case SignerAuthenticode:
		return "Authenticode"
	case SignerCodeGen:
		return "code generation"
	case SignerAntimalware:
		return "antimalware"
	case SignerLsa:
		return "LSA"
	case SignerWindows:
		return "Windows"
	case SignerWinTcb:
		return "WinTcb"
	case SignerWinSystem:
		return "WinSystem"
	case SignerApp:
		return "app"
	}
	return fmt.Sprintf("ProtectionSigner(%d)", uint8(s))
}

// Protection describes how Windows protects a process. The zero value is a
// process without protection.
type Protection struct {
	// Type is the extent of the protection.
	Type ProtectionType
	// Signer says which kind of signature a process needs to open the
	// protected process.
	Signer ProtectionSigner
}

// Protection returns how Windows protects the process.
//
// Windows 8.1 introduced the query. On an earlier version of Windows it
// reports an error.
func (p *Process) Protection() (Protection, error) {
	version, err := sysinfo.OSVersion()
	if err != nil {
		return Protection{}, err
	}
	if !version.AtLeast(6, 3, 0) {
		return Protection{}, fmt.Errorf("query protection of process %d: %w: Windows %s does not report it", p.pid, ErrUnsupported, version)
	}
	var level uint8
	err = windows.NtQueryInformationProcess(
		p.handle,
		processProtectionLevel,
		unsafe.Pointer(&level),
		uint32(unsafe.Sizeof(level)),
		nil,
	)
	if err != nil {
		return Protection{}, fmt.Errorf("query protection of process %d: %w", p.pid, err)
	}
	return Protection{Type: ProtectionType(level & 0x07), Signer: ProtectionSigner(level >> 4)}, nil
}
