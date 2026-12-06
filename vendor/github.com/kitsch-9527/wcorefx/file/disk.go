//go:build windows

package file

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	// ioctlDiskPerformance asks a disk device for its performance counters.
	ioctlDiskPerformance = 0x70020
	// ioctlStorageGetDeviceNumber asks a volume for the number of the
	// device that holds it.
	ioctlStorageGetDeviceNumber = 0x2D1080
)

// storageDeviceNumber mirrors the Win32 STORAGE_DEVICE_NUMBER structure.
type storageDeviceNumber struct {
	DeviceType      uint32
	DeviceNumber    uint32
	PartitionNumber uint32
}

type diskPerformance struct {
	BytesRead    int64
	BytesWritten int64
	ReadTime     int64
	WriteTime    int64
	IdleTime     int64
	ReadCount    uint32
	WriteCount   uint32
	QueueDepth   uint32
	SplitCount   uint32
	// The C compiler aligns QueryTime at eight bytes on 32-bit Windows
	// too, where Go aligns it at four.
	_                   uint32
	QueryTime           int64
	StorageDeviceNumber uint32
	StorageManagerName  [8]uint16
	// The structure is 88 bytes on Windows of both widths.
	_ [4]byte
}

// DiskIOCounters holds disk I/O performance counters.
type DiskIOCounters struct {
	ReadBytes  uint64
	WriteBytes uint64
	ReadCount  uint64
	WriteCount uint64
	ReadTime   uint64 // ms
	WriteTime  uint64 // ms
}

// DiskIO returns the I/O counters of the disk that holds the drive, such as "C:".
func DiskIO(drive string) (*DiskIOCounters, error) {
	path := `\\.\` + drive[:1] + `:`
	handle, err := windows.CreateFile(
		windows.StringToUTF16Ptr(path),
		windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		nil,
		windows.OPEN_EXISTING,
		0,
		0,
	)
	if err != nil {
		return nil, fmt.Errorf("CreateFile(%s) failed: %w", path, err)
	}
	defer windows.CloseHandle(handle)

	perf, err := diskPerformanceOf(handle)
	if err != nil {
		// Windows does not give the counters of a volume, only those of
		// the disk that holds it.
		perf, err = diskPerformanceOfDisk(handle)
		if err != nil {
			return nil, err
		}
	}

	return &DiskIOCounters{
		ReadBytes:  uint64(perf.BytesRead),
		WriteBytes: uint64(perf.BytesWritten),
		ReadCount:  uint64(perf.ReadCount),
		WriteCount: uint64(perf.WriteCount),
		ReadTime:   uint64(perf.ReadTime / 10000), // 100ns units to ms
		WriteTime:  uint64(perf.WriteTime / 10000),
	}, nil
}

// diskPerformanceOf asks the device that handle opens for its performance
// counters.
func diskPerformanceOf(handle windows.Handle) (diskPerformance, error) {
	var perf diskPerformance
	var returned uint32
	err := windows.DeviceIoControl(
		handle,
		ioctlDiskPerformance,
		nil,
		0,
		(*byte)(unsafe.Pointer(&perf)),
		uint32(unsafe.Sizeof(perf)),
		&returned,
		nil,
	)
	if err != nil {
		return diskPerformance{}, fmt.Errorf("DeviceIoControl(IOCTL_DISK_PERFORMANCE) failed: %w", err)
	}
	return perf, nil
}

// diskPerformanceOfDisk asks the physical disk that holds the volume that
// volume opens for its performance counters. A disk carries every volume on
// it, so the counters count the I/O of them all.
func diskPerformanceOfDisk(volume windows.Handle) (diskPerformance, error) {
	var number storageDeviceNumber
	var returned uint32
	err := windows.DeviceIoControl(
		volume,
		ioctlStorageGetDeviceNumber,
		nil,
		0,
		(*byte)(unsafe.Pointer(&number)),
		uint32(unsafe.Sizeof(number)),
		&returned,
		nil,
	)
	if err != nil {
		return diskPerformance{}, fmt.Errorf("DeviceIoControl(IOCTL_STORAGE_GET_DEVICE_NUMBER) failed: %w", err)
	}
	path := fmt.Sprintf(`\\.\PhysicalDrive%d`, number.DeviceNumber)
	disk, err := windows.CreateFile(
		windows.StringToUTF16Ptr(path),
		windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		nil,
		windows.OPEN_EXISTING,
		0,
		0,
	)
	if err != nil {
		return diskPerformance{}, fmt.Errorf("CreateFile(%s) failed: %w", path, err)
	}
	defer windows.CloseHandle(disk)
	return diskPerformanceOf(disk)
}
