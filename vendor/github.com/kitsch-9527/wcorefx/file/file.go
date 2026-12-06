//go:build windows

// Package file reads and writes the files of Windows: their times, their
// attributes, their version information and their hashes.
package file

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
	"unsafe"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
	"golang.org/x/sys/windows"
)

// versionInfoMu serializes access to GetFileVersionInfoSize/GetFileVersionInfo/
// VerQueryValue.  Under the nt51 (XP-compat) Go toolchain concurrent calls to
// version.dll from multiple goroutines can produce spurious errors on 32-bit
// (Wow64).  A single mutex eliminates the race.
var versionInfoMu sync.Mutex

const maxPath = 260

// InfoType names a field of the version information of a file.
type InfoType string

const (
	// FileDescription is the description of the file.
	FileDescription InfoType = "FileDescription"
	// CompanyName is the company that made the file.
	CompanyName InfoType = "CompanyName"
	// OriginalFileName is the name that the file had when it was built.
	OriginalFileName InfoType = "OriginalFileName"
	// LegalCopyright is the copyright of the file.
	LegalCopyright InfoType = "LegalCopyright"
	// ProductName is the name of the product that the file belongs to.
	ProductName InfoType = "ProductName"
	// ProductVersion is the version of the product.
	ProductVersion InfoType = "ProductVersion"
)

// DirEntry is an entry of a directory.
type DirEntry struct {
	// Name is the name of the entry, without the path.
	Name string
	// Path is the path of the entry.
	Path string
	// Size is the size of the file in bytes, and zero for a directory.
	Size int64
	// IsDir reports whether the entry is a directory.
	IsDir bool
	// ModTime is the time at which the entry changed last.
	ModTime time.Time
}

// ListDir returns the entries of the directory at path.
func ListDir(path string) ([]DirEntry, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, fmt.Errorf("read dir failed: %w", err)
	}
	result := make([]DirEntry, 0, len(entries))
	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			continue
		}
		result = append(result, DirEntry{
			Name:    e.Name(),
			Path:    filepath.Join(path, e.Name()),
			Size:    info.Size(),
			IsDir:   e.IsDir(),
			ModTime: info.ModTime(),
		})
	}
	return result, nil
}

// CreateTime returns the time at which the file at path was created.
func CreateTime(path string) (time.Time, error) {
	var creationTime windows.Filetime
	err := getFileTime(path, &creationTime, nil, nil)
	if err != nil {
		return time.Time{}, fmt.Errorf("getFileTime failed: %w", err)
	}
	return winapi.FiletimeToTime(creationTime), nil
}

// AccessTime returns the time at which the file at path was read last.
func AccessTime(path string) (time.Time, error) {
	var lastAccessTime windows.Filetime
	err := getFileTime(path, nil, &lastAccessTime, nil)
	if err != nil {
		return time.Time{}, fmt.Errorf("getFileTime failed: %w", err)
	}
	return winapi.FiletimeToTime(lastAccessTime), nil
}

// ModifyTime returns the time at which the file at path changed last.
func ModifyTime(path string) (time.Time, error) {
	var lastWriteTime windows.Filetime
	err := getFileTime(path, nil, nil, &lastWriteTime)
	if err != nil {
		return time.Time{}, fmt.Errorf("getFileTime failed: %w", err)
	}
	return winapi.FiletimeToTime(lastWriteTime), nil
}

// getFileTime opens the file and retrieves its timestamps.
func getFileTime(path string, creationTime, lastAccessTime, lastWriteTime *windows.Filetime) error {
	path = normalizePath(path)
	handle, err := windows.CreateFile(
		windows.StringToUTF16Ptr(path),
		windows.GENERIC_READ,
		windows.FILE_SHARE_READ,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_ATTRIBUTE_NORMAL,
		0,
	)
	if err != nil {
		return fmt.Errorf("CreateFile failed: %w", err)
	}
	defer windows.CloseHandle(handle)

	err = windows.GetFileTime(handle, creationTime, lastAccessTime, lastWriteTime)
	if err != nil {
		return fmt.Errorf("GetFileTime failed: %w", err)
	}
	return nil
}

// setFileTime opens the file and sets its timestamps.
func setFileTime(path string, creationTime, lastAccessTime, lastWriteTime *windows.Filetime) error {
	path = normalizePath(path)
	handle, err := windows.CreateFile(
		windows.StringToUTF16Ptr(path),
		windows.GENERIC_WRITE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_ATTRIBUTE_NORMAL,
		0,
	)
	if err != nil {
		return fmt.Errorf("CreateFile failed: %w", err)
	}
	defer windows.CloseHandle(handle)

	err = windows.SetFileTime(handle, creationTime, lastAccessTime, lastWriteTime)
	if err != nil {
		return fmt.Errorf("SetFileTime failed: %w", err)
	}
	return nil
}

// Attrs returns the attributes of the file or directory at path, a mask of
// the FILE_ATTRIBUTE values such as FILE_ATTRIBUTE_READONLY.
func Attrs(path string) (uint32, error) {
	path = normalizePath(path)
	ptr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	attrs, err := windows.GetFileAttributes(ptr)
	if err != nil {
		return 0, fmt.Errorf("GetFileAttributes failed: %w", err)
	}
	return attrs, nil
}

// SetAttrs sets the attributes of the file or directory at path, a mask of
// the FILE_ATTRIBUTE values.
func SetAttrs(path string, attrs uint32) error {
	path = normalizePath(path)
	ptr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	if err := windows.SetFileAttributes(ptr, attrs); err != nil {
		return fmt.Errorf("SetFileAttributes failed: %w", err)
	}
	return nil
}

// CopyCreationTime gives the file at dst the creation time of the file at
// src. It copies the FILETIME itself, which keeps the precision of Windows.
func CopyCreationTime(src, dst string) error {
	var creationTime windows.Filetime
	if err := getFileTime(src, &creationTime, nil, nil); err != nil {
		return err
	}
	return setFileTime(dst, &creationTime, nil, nil)
}

// Info returns the field infoType of the version information of the file at
// path. subTranslation selects the language and the code page of the
// translation, such as "040904B0", and nil selects the first one.
func Info(path string, infoType InfoType, subTranslation *string) (string, error) {
	versionInfoMu.Lock()
	defer versionInfoMu.Unlock()

	versionInfo, err := getResourceVersionInfo(path)
	if err != nil {
		return "", fmt.Errorf("getResourceVersionInfo failed: %w", err)
	}
	return getFileInfoByBlock(versionInfo, infoType, subTranslation)
}

// getFileInfoByBlock extracts version information from a version resource block.
func getFileInfoByBlock(versionInfo []byte, infoType InfoType, subTranslation *string) (string, error) {
	if len(versionInfo) < int(unsafe.Sizeof(windows.VS_FIXEDFILEINFO{})) {
		return "", fmt.Errorf("version info buffer too small: %d bytes", len(versionInfo))
	}

	if subTranslation != nil {
		// The caller named the translation, so one attempt is enough.
		subBlock := fmt.Sprintf("\\StringFileInfo\\%s\\%s", *subTranslation, infoType)
		if len(subBlock) > maxPath {
			return "", fmt.Errorf("query path too long (max %d bytes)", maxPath)
		}
		var infoBuf unsafe.Pointer
		var bufLen uint32
		err := windows.VerQueryValue(
			unsafe.Pointer(&versionInfo[0]),
			subBlock,
			unsafe.Pointer(&infoBuf),
			&bufLen,
		)
		if err != nil || infoBuf == nil || bufLen == 0 {
			return "", fmt.Errorf("failed to get %s info: %w", infoType, err)
		}
		return windows.UTF16PtrToString((*uint16)(infoBuf)), nil
	}

	// Auto-detect: query available language/codepage translations.
	type langAndCodePage struct {
		Language uint16
		CodePage uint16
	}
	var translations *langAndCodePage
	var transSize uint32

	err := windows.VerQueryValue(
		unsafe.Pointer(&versionInfo[0]),
		"\\VarFileInfo\\Translation",
		unsafe.Pointer(&translations),
		&transSize,
	)
	if err != nil || translations == nil || transSize < 4 {
		return "", fmt.Errorf("failed to get language/codepage: %w", err)
	}

	numTrans := int(transSize) / int(unsafe.Sizeof(langAndCodePage{}))
	if numTrans == 0 {
		return "", fmt.Errorf("no language/codepage entries found")
	}

	// Iterate through all translations and try each string table.
	// Some PE files store strings only under specific translations;
	// querying the wrong one returns ERROR_RESOURCE_TYPE_NOT_FOUND,
	// particularly on 32-bit (WoW64) where VerQueryValueW may treat
	// puLen as an input constraint.
	transSlice := unsafe.Slice(translations, numTrans)
	var lastErr error
	for _, trans := range transSlice {
		subBlock := fmt.Sprintf(
			"\\StringFileInfo\\%04X%04X\\%s",
			trans.Language,
			trans.CodePage,
			infoType,
		)
		if len(subBlock) > maxPath {
			continue
		}

		var infoBuf unsafe.Pointer
		var bufLen uint32
		err := windows.VerQueryValue(
			unsafe.Pointer(&versionInfo[0]),
			subBlock,
			unsafe.Pointer(&infoBuf),
			&bufLen,
		)
		if err == nil && infoBuf != nil && bufLen > 0 {
			return windows.UTF16PtrToString((*uint16)(infoBuf)), nil
		}
		lastErr = err
	}

	return "", fmt.Errorf("failed to get %s info: %w", infoType, lastErr)
}

// getResourceVersionInfo retrieves the raw version resource data for a file.
func getResourceVersionInfo(path string) ([]byte, error) {
	path = normalizePath(path)
	var zeroHandle windows.Handle
	bufferSize, err := windows.GetFileVersionInfoSize(path, &zeroHandle)
	if err != nil {
		return nil, fmt.Errorf("GetFileVersionInfoSize failed: %w", err)
	}
	if bufferSize == 0 {
		return nil, fmt.Errorf("file has no version information")
	}

	buffer := make([]byte, bufferSize)
	err = windows.GetFileVersionInfo(path, 0, bufferSize, unsafe.Pointer(&buffer[0]))
	if err != nil {
		return nil, fmt.Errorf("GetFileVersionInfo failed: %w", err)
	}
	if len(buffer) < int(unsafe.Sizeof(windows.VS_FIXEDFILEINFO{})) {
		return nil, fmt.Errorf("version info data too small: %d bytes", len(buffer))
	}
	return buffer, nil
}

// VolumeInfo describes a logical volume.
type VolumeInfo struct {
	// Name is the name of the volume, such as `C:\`.
	Name string
	// Label is the label of the volume.
	Label string
	// Type is the file system, such as NTFS or FAT32.
	Type string
	// TotalSize is the size of the volume in bytes.
	TotalSize uint64
	// FreeSize is the space that is free on the volume in bytes.
	FreeSize uint64
}

// Volumes returns the logical volumes of the system.
func Volumes() ([]VolumeInfo, error) {
	drives, err := windows.GetLogicalDrives()
	if err != nil {
		return nil, fmt.Errorf("GetLogicalDrives failed: %w", err)
	}

	var vols []VolumeInfo
	for i := 0; i < 26; i++ {
		if drives&(1<<i) == 0 {
			continue
		}
		root := string(rune('A'+i)) + ":\\"
		info, err := queryVolume(root)
		if err != nil {
			continue
		}
		vols = append(vols, info)
	}
	return vols, nil
}

// queryVolume queries information for a specific volume root path.
func queryVolume(root string) (VolumeInfo, error) {
	rootPtr := windows.StringToUTF16Ptr(root)

	var nameBuf [256]uint16
	var fsBuf [128]uint16
	var serial, maxComp uint32
	var flags uint32

	err := windows.GetVolumeInformation(
		rootPtr,
		&nameBuf[0], uint32(len(nameBuf)),
		&serial, &maxComp, &flags,
		&fsBuf[0], uint32(len(fsBuf)),
	)
	if err != nil {
		return VolumeInfo{}, err
	}

	var freeBytesAvailable, totalBytes, totalFreeBytes uint64
	err = windows.GetDiskFreeSpaceEx(rootPtr, &freeBytesAvailable, &totalBytes, &totalFreeBytes)
	if err != nil {
		return VolumeInfo{}, err
	}

	return VolumeInfo{
		Name:      root,
		Label:     windows.UTF16ToString(nameBuf[:]),
		Type:      windows.UTF16ToString(fsBuf[:]),
		TotalSize: totalBytes,
		FreeSize:  totalFreeBytes,
	}, nil
}

// FileVersion is the version of a file, in its four parts.
type FileVersion struct {
	Major    uint32
	Minor    uint32
	Build    uint32
	Revision uint32
}

// String returns the version in the form "major.minor.build.revision".
func (v FileVersion) String() string {
	return fmt.Sprintf("%d.%d.%d.%d", v.Major, v.Minor, v.Build, v.Revision)
}

// VersionInfo returns the version of the file at path.
func VersionInfo(path string) (FileVersion, error) {
	versionInfo, err := getResourceVersionInfo(path)
	if err != nil {
		return FileVersion{}, fmt.Errorf("getResourceVersionInfo failed: %w", err)
	}

	if len(versionInfo) < int(unsafe.Sizeof(windows.VS_FIXEDFILEINFO{})) {
		return FileVersion{}, fmt.Errorf("version info buffer too small: %d bytes", len(versionInfo))
	}
	var fixedInfo *windows.VS_FIXEDFILEINFO
	bufferSize := uint32(unsafe.Sizeof(*fixedInfo))
	err = windows.VerQueryValue(
		unsafe.Pointer(&versionInfo[0]),
		"\\",
		unsafe.Pointer(&fixedInfo),
		&bufferSize,
	)
	if err != nil || fixedInfo == nil {
		return FileVersion{}, fmt.Errorf("VerQueryValue failed: %w", err)
	}

	return FileVersion{
		Major:    fixedInfo.FileVersionMS >> 16,
		Minor:    fixedInfo.FileVersionMS & 0xFFFF,
		Build:    fixedInfo.FileVersionLS >> 16,
		Revision: fixedInfo.FileVersionLS & 0xFFFF,
	}, nil
}

// Sha1 returns the SHA-1 hash of the file at path in lower-case hexadecimal.
func Sha1(path string) (string, error) {
	path = normalizePath(path)
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open file failed: %w", err)
	}
	defer f.Close()

	h := sha1.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", fmt.Errorf("sha1 compute failed: %w", err)
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}

// DirDel removes the path, and reports no error for a path that does not
// exist.
func DirDel(path string) error {
	if err := os.RemoveAll(path); err != nil {
		return fmt.Errorf("remove %s failed: %w", path, err)
	}
	return nil
}

// Exists reports whether the path exists.
func Exists(path string) bool {
	path = normalizePath(path)
	_, err := os.Stat(path)
	return err == nil
}

// EnsureDir creates the directory at path and the directories above it. A
// path that exists and is not a directory is an error.
func EnsureDir(path string) error {
	info, err := os.Stat(path)
	if err == nil {
		if info.IsDir() {
			return nil
		}
		return fmt.Errorf("path exists and is not a directory: %s", path)
	}
	if !os.IsNotExist(err) {
		return fmt.Errorf("access %s failed: %w", path, err)
	}
	return os.MkdirAll(path, 0777)
}

// ResetDir removes the directory at path and creates it again, empty.
func ResetDir(path string) error {
	if err := os.RemoveAll(path); err != nil {
		return fmt.Errorf("remove %s failed: %w", path, err)
	}
	return os.MkdirAll(path, 0777)
}
