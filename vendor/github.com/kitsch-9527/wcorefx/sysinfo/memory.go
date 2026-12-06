//go:build windows

package sysinfo

import (
	"fmt"
	"unsafe"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
)

// MemoryInfo describes the physical memory of the system and the memory that
// the system has committed. Sizes are in bytes.
type MemoryInfo struct {
	// Total is the amount of physical memory and Available the part of it
	// that is available for use.
	Total     uint64
	Available uint64
	// Load is the percentage of physical memory in use, from 0 to 100.
	Load uint32
	// CommitTotal is the memory that the system has committed and
	// CommitLimit the most it can commit, which is the physical memory and
	// the paging files together.
	CommitTotal uint64
	CommitLimit uint64
}

// Memory returns information about the physical memory of the system and
// the commit charge.
func Memory() (MemoryInfo, error) {
	status, err := queryMemoryStatus()
	if err != nil {
		return MemoryInfo{}, err
	}
	performance, err := queryPerformanceInfo()
	if err != nil {
		return MemoryInfo{}, err
	}
	return MemoryInfo{
		Total:       status.TotalPhysical,
		Available:   status.AvailablePhysical,
		Load:        status.Load,
		CommitTotal: bytesOf(performance.CommitTotal, performance.PageSize),
		CommitLimit: bytesOf(performance.CommitLimit, performance.PageSize),
	}, nil
}

// SwapInfo describes the use of the paging files. Sizes are in bytes.
type SwapInfo struct {
	// Total is the size of the paging files.
	Total uint64
	// Used is the part of the paging files in use and Free the part that
	// is not.
	Used uint64
	Free uint64
	// UsedPercent is the percentage of the paging files in use, from 0 to
	// 100.
	UsedPercent float64
}

// Swap returns information about the use of the paging files.
//
// Total is the commit limit without the physical memory, and Used is the
// commit charge without the physical memory. The latter approximates how
// much Windows has put into the paging files. Without a paging file every
// value is zero.
func Swap() (SwapInfo, error) {
	performance, err := queryPerformanceInfo()
	if err != nil {
		return SwapInfo{}, err
	}
	physical := bytesOf(performance.PhysicalTotal, performance.PageSize)
	swap := SwapInfo{Total: bytesOf(performance.CommitLimit, performance.PageSize) - physical}
	if commit := bytesOf(performance.CommitTotal, performance.PageSize); commit > physical {
		swap.Used = commit - physical
	}
	swap.Free = swap.Total - swap.Used
	if swap.Total > 0 {
		swap.UsedPercent = float64(swap.Used) / float64(swap.Total) * 100
	}
	return swap, nil
}

// queryMemoryStatus returns the memory status that GlobalMemoryStatusEx
// reports.
func queryMemoryStatus() (winapi.MemoryStatusEx, error) {
	status := winapi.MemoryStatusEx{Size: uint32(unsafe.Sizeof(winapi.MemoryStatusEx{}))}
	if err := winapi.GlobalMemoryStatusEx(&status); err != nil {
		return winapi.MemoryStatusEx{}, fmt.Errorf("query memory status: %w", err)
	}
	return status, nil
}

// bytesOf returns the size in bytes of a count of pages.
func bytesOf(pages, pageSize uintptr) uint64 {
	// The multiplication is done in uint64 because the product does not
	// fit in uintptr on 32-bit systems.
	return uint64(pages) * uint64(pageSize)
}

func queryPerformanceInfo() (winapi.PerformanceInformation, error) {
	info := winapi.PerformanceInformation{Size: uint32(unsafe.Sizeof(winapi.PerformanceInformation{}))}
	if err := winapi.GetPerformanceInfo(&info, info.Size); err != nil {
		return winapi.PerformanceInformation{}, fmt.Errorf("query performance information: %w", err)
	}
	return info, nil
}
