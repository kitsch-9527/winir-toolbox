//go:build windows

package process

import (
	"fmt"
	"time"
	"unsafe"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
	"golang.org/x/sys/windows"
)

// Times are the times that Windows records for a process.
type Times struct {
	// Creation is the time at which the process was created.
	Creation time.Time
	// Exit is the time at which the process ended. It is the zero time
	// while the process runs.
	Exit time.Time
	// Kernel and User are the time that the threads of the process have
	// spent in kernel mode and in user mode.
	Kernel time.Duration
	User   time.Duration
}

// Times returns the times that Windows records for the process.
func (p *Process) Times() (Times, error) {
	var creation, exit, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(p.handle, &creation, &exit, &kernel, &user); err != nil {
		return Times{}, fmt.Errorf("query times of process %d: %w", p.pid, err)
	}
	return Times{
		Creation: winapi.FiletimeToTime(creation),
		Exit:     winapi.FiletimeToTime(exit),
		Kernel:   time.Duration(kernel.Nanoseconds()),
		User:     time.Duration(user.Nanoseconds()),
	}, nil
}

// MemoryUsage describes the memory that a process uses. Sizes are in bytes.
type MemoryUsage struct {
	// WorkingSet is the memory of the process that is in physical memory,
	// and PeakWorkingSet is the largest working set it had.
	WorkingSet     uint64
	PeakWorkingSet uint64
	// Private is the memory that the process has committed for itself,
	// which counts against the paging files, and PeakPrivate is the
	// largest value it had. Windows reports the values as page file usage.
	Private     uint64
	PeakPrivate uint64
	// PagedPool and NonpagedPool are the parts of the kernel pools that
	// the process has used.
	PagedPool    uint64
	NonpagedPool uint64
	// PageFaultCount is the number of page faults of the process.
	PageFaultCount uint32
}

// MemoryUsage returns how much memory the process uses.
func (p *Process) MemoryUsage() (MemoryUsage, error) {
	var counters winapi.ProcessMemoryCounters
	counters.Size = uint32(unsafe.Sizeof(counters))
	err := p.withAccess(windows.PROCESS_QUERY_INFORMATION, func(handle windows.Handle) error {
		return winapi.GetProcessMemoryInfo(handle, &counters, counters.Size)
	})
	if err != nil {
		return MemoryUsage{}, fmt.Errorf("query memory of process %d: %w", p.pid, err)
	}
	return MemoryUsage{
		WorkingSet:     uint64(counters.WorkingSetSize),
		PeakWorkingSet: uint64(counters.PeakWorkingSetSize),
		Private:        uint64(counters.PagefileUsage),
		PeakPrivate:    uint64(counters.PeakPagefileUsage),
		PagedPool:      uint64(counters.QuotaPagedPoolUsage),
		NonpagedPool:   uint64(counters.QuotaNonPagedPoolUsage),
		PageFaultCount: counters.PageFaultCount,
	}, nil
}

// IOCounters are the I/O operations that a process has performed. They count
// every handle of the process: files, pipes and devices alike.
type IOCounters struct {
	// ReadOperations, WriteOperations and OtherOperations are the numbers
	// of read operations, write operations and other operations, such as
	// one that queries information.
	ReadOperations  uint64
	WriteOperations uint64
	OtherOperations uint64
	// ReadBytes, WriteBytes and OtherBytes are the numbers of bytes that
	// the operations transferred.
	ReadBytes  uint64
	WriteBytes uint64
	OtherBytes uint64
}

// IOCounters returns the counters of the I/O operations that the process has
// performed.
func (p *Process) IOCounters() (IOCounters, error) {
	var counters winapi.IOCounters
	err := p.withAccess(windows.PROCESS_QUERY_INFORMATION, func(handle windows.Handle) error {
		return winapi.GetProcessIoCounters(handle, &counters)
	})
	if err != nil {
		return IOCounters{}, fmt.Errorf("query I/O counters of process %d: %w", p.pid, err)
	}
	return IOCounters{
		ReadOperations:  counters.ReadOperationCount,
		WriteOperations: counters.WriteOperationCount,
		OtherOperations: counters.OtherOperationCount,
		ReadBytes:       counters.ReadTransferCount,
		WriteBytes:      counters.WriteTransferCount,
		OtherBytes:      counters.OtherTransferCount,
	}, nil
}

// HandleCount returns the number of handles that the process has open.
func (p *Process) HandleCount() (uint32, error) {
	var count uint32
	err := p.withAccess(windows.PROCESS_QUERY_INFORMATION, func(handle windows.Handle) error {
		return winapi.GetProcessHandleCount(handle, &count)
	})
	if err != nil {
		return 0, fmt.Errorf("query handle count of process %d: %w", p.pid, err)
	}
	return count, nil
}
