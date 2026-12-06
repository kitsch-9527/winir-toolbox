//go:build windows

package sysinfo

import (
	"fmt"
	"strings"

	"golang.org/x/sys/windows"
)

// Drives returns the logical drives of the system.
func Drives() ([]DriveInfo, error) {
	roots, err := logicalDriveRoots()
	if err != nil {
		return nil, err
	}

	drives := make([]DriveInfo, 0, len(roots))
	for _, root := range roots {
		rootPtr, err := windows.UTF16PtrFromString(root)
		if err != nil {
			return nil, fmt.Errorf("encode drive root %q: %w", root, err)
		}
		drive := DriveInfo{Root: root, Type: DriveType(windows.GetDriveType(rootPtr))}
		// Some drives report no size, an empty CD-ROM drive for example.
		if err := windows.GetDiskFreeSpaceEx(rootPtr, nil, &drive.TotalBytes, &drive.FreeBytes); err != nil {
			drive.TotalBytes, drive.FreeBytes = 0, 0
		}
		drives = append(drives, drive)
	}
	return drives, nil
}

// logicalDriveRoots returns the root paths of all logical drives, such as
// `C:\`.
func logicalDriveRoots() ([]string, error) {
	buffer := make([]uint16, 256)
	for {
		length, err := windows.GetLogicalDriveStrings(uint32(len(buffer)), &buffer[0])
		if err != nil {
			return nil, fmt.Errorf("query logical drives: %w", err)
		}
		if int(length) > len(buffer) {
			// The buffer is too small and length is the size it needs.
			buffer = make([]uint16, length)
			continue
		}
		var roots []string
		for _, root := range strings.Split(windows.UTF16ToString(buffer[:length]), "\x00") {
			if root != "" {
				roots = append(roots, root)
			}
		}
		return roots, nil
	}
}

// DriveType is the kind of a logical drive.
type DriveType uint32

const (
	DriveUnknown         DriveType = windows.DRIVE_UNKNOWN
	DriveNoRootDirectory DriveType = windows.DRIVE_NO_ROOT_DIR
	DriveRemovable       DriveType = windows.DRIVE_REMOVABLE
	DriveFixed           DriveType = windows.DRIVE_FIXED
	DriveRemote          DriveType = windows.DRIVE_REMOTE
	DriveCDROM           DriveType = windows.DRIVE_CDROM
	DriveRAMDisk         DriveType = windows.DRIVE_RAMDISK
)

// String returns the name of the drive type.
func (t DriveType) String() string {
	switch t {
	case DriveUnknown:
		return "unknown"
	case DriveNoRootDirectory:
		return "no root directory"
	case DriveRemovable:
		return "removable"
	case DriveFixed:
		return "fixed"
	case DriveRemote:
		return "remote"
	case DriveCDROM:
		return "CD-ROM"
	case DriveRAMDisk:
		return "RAM disk"
	}
	return fmt.Sprintf("DriveType(%d)", uint32(t))
}

// DriveInfo describes a logical drive.
type DriveInfo struct {
	// Root is the root path of the drive, such as `C:\`.
	Root string
	// Type is the kind of the drive.
	Type DriveType
	// TotalBytes and FreeBytes are the size of the drive and the space on
	// it that is free. Both are zero when the drive reports no size, which
	// an empty CD-ROM drive does not.
	TotalBytes uint64
	FreeBytes  uint64
}
