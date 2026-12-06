package fs

import "golang.org/x/sys/windows"

// DiskFree 返回卷上调用者可用的空闲字节数（GetDiskFreeSpaceEx）。
// vol 形如 "C:"（normalizeDrive 归一化后加卷根反斜杠）。
func DiskFree(vol string) (uint64, error) {
	root := normalizeDrive(vol) + `\`
	rootPtr, err := windows.UTF16PtrFromString(root)
	if err != nil {
		return 0, err
	}
	var free, total, totalFree uint64
	if err := windows.GetDiskFreeSpaceEx(rootPtr, &free, &total, &totalFree); err != nil {
		return 0, err
	}
	return free, nil
}
