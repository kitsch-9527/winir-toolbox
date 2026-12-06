//go:build windows

package process

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"unsafe"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
	"golang.org/x/sys/windows"
)

// Memory reads the memory of a process through a handle with the right to
// query the process and to read its memory. Close releases the handle.
//
// Memory implements io.ReaderAt over the memory of the process: the offset
// of a read is the address in the process.
type Memory struct {
	pid    uint32
	handle windows.Handle
	// wide says whether the addresses of the process need 64 bits, which is
	// not the case for a process under WoW64.
	wide bool
}

// Memory returns a reader for the memory of the process. The caller closes
// it.
func (p *Process) Memory() (*Memory, error) {
	handle, err := windows.OpenProcess(readAccess, false, p.pid)
	if err != nil {
		return nil, fmt.Errorf("open process %d: %w", p.pid, err)
	}
	wow64, err := isWow64(handle)
	if err != nil {
		windows.CloseHandle(handle)
		return nil, fmt.Errorf("open the memory of process %d: %w", p.pid, err)
	}
	return &Memory{pid: p.pid, handle: handle, wide: !wow64}, nil
}

// PID returns the process ID of the process whose memory m reads.
func (m *Memory) PID() uint32 {
	return m.pid
}

// Close releases the handle to the process.
func (m *Memory) Close() error {
	if m.handle == 0 {
		return nil
	}
	handle := m.handle
	m.handle = 0
	if err := windows.CloseHandle(handle); err != nil {
		return fmt.Errorf("close the handle for the memory of process %d: %w", m.pid, err)
	}
	return nil
}

// ReadAt reads the memory of the process into buffer, starting at the
// address off. It implements io.ReaderAt.
func (m *Memory) ReadAt(buffer []byte, off int64) (int, error) {
	if off < 0 {
		return 0, fmt.Errorf("read the memory of process %d: the address %d is negative", m.pid, off)
	}
	if len(buffer) == 0 {
		return 0, nil
	}

	var read int
	var err error
	if m.wide {
		read, err = readInto64(m.handle, uint64(off), buffer)
	} else {
		read, err = readInto32(m.handle, uint32(off), buffer)
	}
	if err != nil {
		return read, fmt.Errorf("read %d bytes at %#x of process %d: %w", len(buffer), off, m.pid, err)
	}
	if read < len(buffer) {
		return read, io.ErrUnexpectedEOF
	}
	return read, nil
}

// Region is a range of the memory of a process that Windows manages as one:
// its pages have the same state, protection and type.
type Region struct {
	// Address is the address at which the region starts and Size is its
	// size in bytes.
	Address uintptr
	Size    uintptr
	// Protect is the access that the pages of the region grant. It
	// includes the modifiers ProtectGuard, ProtectNoCache and
	// ProtectWriteCombine where they apply.
	Protect Protect
	// AllocationProtect is the protection that the memory had when it was
	// reserved.
	AllocationProtect Protect
	// Type says what the region holds.
	Type MemoryType
}

// Protect is the access that the pages of a memory region grant.
type Protect uint32

const (
	ProtectNoAccess         Protect = 0x01
	ProtectReadOnly         Protect = 0x02
	ProtectReadWrite        Protect = 0x04
	ProtectWriteCopy        Protect = 0x08
	ProtectExecute          Protect = 0x10
	ProtectExecuteRead      Protect = 0x20
	ProtectExecuteReadWrite Protect = 0x40
	ProtectExecuteWriteCopy Protect = 0x80

	// ProtectGuard, ProtectNoCache and ProtectWriteCombine modify a
	// protection.
	ProtectGuard        Protect = 0x100
	ProtectNoCache      Protect = 0x200
	ProtectWriteCombine Protect = 0x400
)

var protectNames = []flagName{
	{ProtectNoAccess, "no access"},
	{ProtectReadOnly, "read"},
	{ProtectReadWrite, "read write"},
	{ProtectWriteCopy, "write copy"},
	{ProtectExecute, "execute"},
	{ProtectExecuteRead, "execute read"},
	{ProtectExecuteReadWrite, "execute read write"},
	{ProtectExecuteWriteCopy, "execute write copy"},
}

// flagName pairs a flag with the name that Protect.String reports for it.
type flagName struct {
	flag Protect
	name string
}

// Executable reports whether the protection lets code in the region run.
func (p Protect) Executable() bool {
	return p&0xf0 != 0
}

// Writable reports whether the protection lets the process change the memory.
func (p Protect) Writable() bool {
	return p&0xcc != 0
}

// String returns the names of the access rights and of the modifiers of the
// protection, joined with "|".
func (p Protect) String() string {
	var names []string
	for _, n := range protectNames {
		if p&n.flag != 0 {
			names = append(names, n.name)
		}
	}
	if p&ProtectGuard != 0 {
		names = append(names, "guard")
	}
	if p&ProtectNoCache != 0 {
		names = append(names, "no cache")
	}
	if p&ProtectWriteCombine != 0 {
		names = append(names, "write combine")
	}
	if len(names) == 0 {
		return fmt.Sprintf("Protect(%d)", uint32(p))
	}
	return strings.Join(names, "|")
}

// MemoryType says what a memory region holds.
type MemoryType uint32

const (
	// TypeImage is the image of a module.
	TypeImage MemoryType = 0x1000000
	// TypeMapped is a file that the process mapped into its memory.
	TypeMapped MemoryType = 0x40000
	// TypePrivate is memory that the process allocated.
	TypePrivate MemoryType = 0x20000
)

// String returns the name of the type of a memory region.
func (t MemoryType) String() string {
	switch t {
	case TypeImage:
		return "image"
	case TypeMapped:
		return "mapped"
	case TypePrivate:
		return "private"
	}
	return fmt.Sprintf("MemoryType(%d)", uint32(t))
}

const (
	// memoryBasicInfoClass is the information class MemoryBasicInformation
	// of NtQueryVirtualMemory.
	memoryBasicInfoClass = 0
	// memoryCommitted is the state MEM_COMMIT of a memory region.
	memoryCommitted = 0x1000
	// minAddress is the address at which the regions of a process start.
	minAddress uintptr = 0x10000
)

// Regions returns the committed regions of the memory of the process in the
// order of their addresses.
//
// A 32-bit process cannot query addresses beyond 4 GiB, so it gets only the
// regions below that mark for a 64-bit process.
func (m *Memory) Regions() ([]Region, error) {
	var regions []Region
	for address := minAddress; address < maxAddress; {
		var info winapi.MemoryBasicInformation
		err := winapi.NtQueryVirtualMemory(m.handle, address, memoryBasicInfoClass, unsafe.Pointer(&info), unsafe.Sizeof(info), nil)
		if err != nil {
			if errors.Is(err, windows.STATUS_INVALID_PARAMETER) {
				return regions, nil
			}
			return nil, fmt.Errorf("query the memory region at %#x of process %d: %w", address, m.pid, err)
		}

		if info.State == memoryCommitted {
			regions = append(regions, Region{
				Address:           info.BaseAddress,
				Size:              info.RegionSize,
				Protect:           Protect(info.Protect),
				AllocationProtect: Protect(info.AllocationProtect),
				Type:              MemoryType(info.Type),
			})
		}
		next := info.BaseAddress + info.RegionSize
		if next <= address {
			break
		}
		address = next
	}
	return regions, nil
}
