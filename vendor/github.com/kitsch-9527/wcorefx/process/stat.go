//go:build windows

package process

import (
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"time"
	"unsafe"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
	"github.com/kitsch-9527/wcorefx/sysinfo"
	"golang.org/x/sys/windows"
)

// Stat is what the kernel records about a process. The kernel reports it for
// every process, also for one that Open cannot open.
type Stat struct {
	PID       uint32
	ParentPID uint32
	// Name is the file name of the executable, such as "notepad.exe".
	Name string
	// ImagePath is the path of the executable in the namespace of the
	// kernel, such as `\Device\HarddiskVolume2\Windows\notepad.exe`. It is
	// empty where the kernel reports only the file name.
	ImagePath   string
	SessionID   uint32
	ThreadCount uint32
	HandleCount uint32
	// CreateTime is the time at which the process was created.
	CreateTime time.Time
	// Kernel and User are the time that the threads of the process have
	// spent in kernel mode and in user mode.
	Kernel time.Duration
	User   time.Duration
	// IO holds the counters of the I/O operations of the process.
	IO IOCounters
}

// Stats returns a Stat for every process of the system except the idle
// process. Windows Vista introduced the form in which the kernel reports the
// statistics; on an earlier version Stats reports an error.
func Stats() ([]Stat, error) {
	version, err := sysinfo.OSVersion()
	if err != nil {
		return nil, err
	}
	if !version.AtLeast(6, 0, 0) {
		return nil, fmt.Errorf("query process statistics: %w: Windows %s does not report them in this form", ErrUnsupported, version)
	}
	buffer, err := querySystemInformation(windows.SystemProcessInformation, 64*1024)
	if err != nil {
		return nil, fmt.Errorf("query process statistics: %w", err)
	}
	stats, err := parseStats(buffer)
	if err != nil {
		return nil, fmt.Errorf("query process statistics: %w", err)
	}
	return stats, nil
}

// querySystemInformation returns the buffer that NtQuerySystemInformation
// fills for the class, which has at least the size given. The buffer grows
// while Windows reports that the information does not fit into it.
func querySystemInformation(class int32, size uint32) ([]byte, error) {
	const attempts = 8
	for i := 0; i < attempts; i++ {
		buffer := make([]byte, size)
		var returned uint32
		err := windows.NtQuerySystemInformation(class, unsafe.Pointer(&buffer[0]), size, &returned)
		if err == nil {
			return buffer, nil
		}
		tooSmall := errors.Is(err, windows.STATUS_INFO_LENGTH_MISMATCH) ||
			errors.Is(err, windows.STATUS_BUFFER_TOO_SMALL)
		if !tooSmall || i == attempts-1 {
			return nil, err
		}
		// Some classes report the size that they need and some do not.
		if returned > size {
			size = returned + 4096
		} else {
			size *= 2
		}
	}
	panic("unreachable")
}

// systemProcessInfo mirrors the Win32 SYSTEM_PROCESS_INFORMATION structure as
// Windows Vista and later report it.
//
// The 64-bit fields are byte arrays so that the layout is the same on every
// architecture: on 32-bit Windows the fields follow each other without
// alignment gaps.
type systemProcessInfo struct {
	NextEntryOffset              uint32
	NumberOfThreads              uint32
	WorkingSetPrivateSize        [8]byte
	HardFaultCount               uint32
	NumberOfThreadsHighWatermark uint32
	CycleTime                    [8]byte
	CreateTime                   [8]byte
	UserTime                     [8]byte
	KernelTime                   [8]byte
	ImageName                    winapi.UnicodeString
	BasePriority                 int32
	UniqueProcessID              uintptr
	InheritedFromUniqueProcessID uintptr
	HandleCount                  uint32
	SessionID                    uint32
	UniqueProcessKey             uintptr
	PeakVirtualSize              uintptr
	VirtualSize                  uintptr
	PageFaultCount               uint32
	PeakWorkingSetSize           uintptr
	WorkingSetSize               uintptr
	QuotaPeakPagedPoolUsage      uintptr
	QuotaPagedPoolUsage          uintptr
	QuotaPeakNonPagedPoolUsage   uintptr
	QuotaNonPagedPoolUsage       uintptr
	PagefileUsage                uintptr
	PeakPagefileUsage            uintptr
	PrivatePageCount             uintptr
	ReadOperationCount           [8]byte
	WriteOperationCount          [8]byte
	OtherOperationCount          [8]byte
	ReadTransferCount            [8]byte
	WriteTransferCount           [8]byte
	OtherTransferCount           [8]byte
}

// parseStats converts the records that NtQuerySystemInformation returned for
// SystemProcessInformation. The records form a list in which each record
// says how far the next one starts; the last record says zero.
func parseStats(buffer []byte) ([]Stat, error) {
	size := int(unsafe.Sizeof(systemProcessInfo{}))
	var stats []Stat
	for offset := 0; ; {
		if offset < 0 || len(buffer)-offset < size {
			return nil, fmt.Errorf("record at %d does not fit into the %d returned bytes", offset, len(buffer))
		}
		record := (*systemProcessInfo)(unsafe.Pointer(&buffer[offset]))
		// The idle process has the ID zero and is not a process.
		if record.UniqueProcessID != 0 {
			stats = append(stats, statOf(record, buffer[offset:]))
		}
		if record.NextEntryOffset == 0 {
			return stats, nil
		}
		next := uint64(record.NextEntryOffset)
		// A record takes at least the size of the structure. A shorter
		// distance would lead back into the record or around in a circle.
		if next < uint64(size) {
			return nil, fmt.Errorf("record at %d says that the next one starts %d bytes behind it, which is not a record", offset, next)
		}
		if uint64(offset)+next+uint64(size) > uint64(len(buffer)) {
			return nil, fmt.Errorf("the record at %d does not fit into the %d returned bytes", uint64(offset)+next, len(buffer))
		}
		// A record starts at an aligned address, because its fields need
		// one.
		if next%uint64(unsafe.Alignof(systemProcessInfo{})) != 0 {
			return nil, fmt.Errorf("record at %d says that the next one starts %d bytes behind it, which is not a record", offset, next)
		}
		offset += int(next)
	}
}

// statOf converts one record. recordBuffer is the part of the returned
// buffer that starts with the record; the image name lies behind it.
func statOf(record *systemProcessInfo, recordBuffer []byte) Stat {
	stat := Stat{
		PID:         uint32(record.UniqueProcessID),
		ParentPID:   uint32(record.InheritedFromUniqueProcessID),
		SessionID:   record.SessionID,
		ThreadCount: record.NumberOfThreads,
		HandleCount: record.HandleCount,
		CreateTime:  filetimeOf(record.CreateTime),
		// The times are in units of 100 nanoseconds.
		Kernel: time.Duration(binary.LittleEndian.Uint64(record.KernelTime[:])) * 100,
		User:   time.Duration(binary.LittleEndian.Uint64(record.UserTime[:])) * 100,
		IO: IOCounters{
			ReadOperations:  binary.LittleEndian.Uint64(record.ReadOperationCount[:]),
			WriteOperations: binary.LittleEndian.Uint64(record.WriteOperationCount[:]),
			OtherOperations: binary.LittleEndian.Uint64(record.OtherOperationCount[:]),
			ReadBytes:       binary.LittleEndian.Uint64(record.ReadTransferCount[:]),
			WriteBytes:      binary.LittleEndian.Uint64(record.WriteTransferCount[:]),
			OtherBytes:      binary.LittleEndian.Uint64(record.OtherTransferCount[:]),
		},
	}
	stat.Name, stat.ImagePath = imageName(record.ImageName, recordBuffer)
	return stat
}

// imageName returns the file name and, where the kernel reports a full path,
// the path of the executable that name records.
func imageName(name winapi.UnicodeString, recordBuffer []byte) (file, path string) {
	full := name.StringIn(recordBuffer)
	if base := strings.LastIndexByte(full, '\\'); base >= 0 {
		return full[base+1:], full
	}
	return full, ""
}

// filetimeOf converts a FILETIME that a record stores as bytes into a time.
func filetimeOf(bytes [8]byte) time.Time {
	return winapi.FiletimeToTime(windows.Filetime{
		LowDateTime:  binary.LittleEndian.Uint32(bytes[:4]),
		HighDateTime: binary.LittleEndian.Uint32(bytes[4:]),
	})
}
