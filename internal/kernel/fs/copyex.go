package fs

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// ── OnConflict ──────────────────────────────────────────────────────────

// OnConflict 控制目标已存在时的行为。
type OnConflict int

const (
	// OnConflictOverwrite 覆盖目标。
	OnConflictOverwrite OnConflict = iota
	// OnConflictSkip 目标已存在时跳过。
	OnConflictSkip
	// OnConflictError 目标已存在时报错。
	OnConflictError
)

// CopyFileExResult copy_fileex 原语的返回结果（三态不抛）。
type CopyFileExResult struct {
	Status   string   // "copied" | "skipped" | "error"
	Reason   string   // skipped/error: dest_exists | sharing_violation | disk_full | src_not_found | src_is_dir | dest_is_dir
	Warnings []string // copied 可选（本原语不产，re-stat 警告留 star 层）
}

const (
	copyStatusCopied  = "copied"
	copyStatusSkipped = "skipped"
	copyStatusError   = "error"
)

const (
	copyReasonDestExists       = "dest_exists"
	copyReasonSharingViolation = "sharing_violation"
	copyReasonDiskFull         = "disk_full"
	copyReasonSrcNotFound      = "src_not_found"
	copyReasonSrcIsDir         = "src_is_dir"
	copyReasonDestIsDir        = "dest_is_dir"
)

// CopyFileExW syscall —— vendor golang.org/x/sys/windows 无绑定，此处自建。
var procCopyFileExW = syscall.NewLazyDLL("kernel32.dll").NewProc("CopyFileExW")

// COPY_FILE_FAIL_IF_EXISTS（0x1）未使用：skip/error 的 dest 独占判定走
// MoveFileExW 无覆盖 rename（同原子 rename 一步完成，无 TOCTOU 窗口），
// 而非 COPY_FILE_FAIL_IF_EXISTS 直拷（直拷会留半截正式文件）。

// CopyFileEx 用 CopyFileExW 复制 src→dst，按 onConflict/atomic 决定落盘方式。
// 已知可处理错误映射为 Result.Status/Reason（err=nil）；未映射错误返回 err。
//
// onConflict=skip/error 强制原子（dest 存在判据依赖"完整文件"，非原子直拷
// 崩溃留半截会被 skip 误当完整）。
func CopyFileEx(src, dst string, onConflict OnConflict, atomic bool) (CopyFileExResult, error) {
	src = LongPath(src)
	dst = LongPath(dst)

	srcInfo, err := os.Stat(src)
	if err != nil {
		if os.IsNotExist(err) {
			return CopyFileExResult{Status: copyStatusError, Reason: copyReasonSrcNotFound}, nil
		}
		return CopyFileExResult{Status: copyStatusError}, err
	}
	if srcInfo.IsDir() {
		return CopyFileExResult{Status: copyStatusError, Reason: copyReasonSrcIsDir}, nil
	}
	if dstInfo, err := os.Stat(dst); err == nil && dstInfo.IsDir() {
		return CopyFileExResult{Status: copyStatusError, Reason: copyReasonDestIsDir}, nil
	}

	if onConflict == OnConflictSkip || onConflict == OnConflictError {
		atomic = true
	}

	if atomic {
		return copyFileExAtomic(src, dst, onConflict)
	}
	return copyFileExDirect(src, dst)
}

// copyFileExDirect 非原子直拷（仅 overwrite 合法，重跑覆盖自愈）。
func copyFileExDirect(src, dst string) (CopyFileExResult, error) {
	if err := copyFileExSyscall(src, dst, 0); err != nil {
		return mapCopyError(err)
	}
	return CopyFileExResult{Status: copyStatusCopied, Warnings: []string{}}, nil
}

// copyFileExAtomic 原子落盘：写 <dst>.<rand>.part → 按 onConflict 独占/覆盖 rename。
// 失败只删 .part；正式 dst 只在 rename 成功后出现（.part=未完成，dst=完成）。
func copyFileExAtomic(src, dst string, onConflict OnConflict) (CopyFileExResult, error) {
	cleanupOrphanParts(dst)

	part := dst + "." + randSuffix() + ".part"
	if err := copyFileExSyscall(src, part, 0); err != nil {
		os.Remove(part)
		return mapCopyError(err)
	}

	if onConflict == OnConflictSkip || onConflict == OnConflictError {
		// 独占 rename（无 MOVEFILE_REPLACE_EXISTING）：dest 已存在 → ERROR_ALREADY_EXISTS。
		if err := moveFileEx(part, dst, windows.MOVEFILE_WRITE_THROUGH); err != nil {
			os.Remove(part)
			if errors.Is(err, windows.ERROR_ALREADY_EXISTS) || errors.Is(err, windows.ERROR_FILE_EXISTS) {
				status := copyStatusError
				if onConflict == OnConflictSkip {
					status = copyStatusSkipped
				}
				return CopyFileExResult{Status: status, Reason: copyReasonDestExists}, nil
			}
			return CopyFileExResult{Status: copyStatusError}, err
		}
	} else {
		if err := moveFileEx(part, dst, windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH); err != nil {
			os.Remove(part)
			return CopyFileExResult{Status: copyStatusError}, err
		}
	}
	return CopyFileExResult{Status: copyStatusCopied, Warnings: []string{}}, nil
}

// copyFileExSyscall 直接调 kernel32 CopyFileExW。
// lpProgressRoutine/lpData/pbCancel 传 nil（无进度/取消需求）。
func copyFileExSyscall(src, dst string, flags uint32) error {
	srcPtr, err := windows.UTF16PtrFromString(src)
	if err != nil {
		return err
	}
	dstPtr, err := windows.UTF16PtrFromString(dst)
	if err != nil {
		return err
	}
	r1, _, e1 := syscall.SyscallN(procCopyFileExW.Addr(),
		uintptr(unsafe.Pointer(srcPtr)), // lpExistingFileName
		uintptr(unsafe.Pointer(dstPtr)), // lpNewFileName
		0,                               // lpProgressRoutine (NULL)
		0,                               // lpData (NULL)
		0,                               // pbCancel (NULL)
		uintptr(flags))                  // dwCopyFlags
	if r1 == 0 {
		if e1 != 0 {
			return e1
		}
		return syscall.ERROR_ACCESS_DENIED
	}
	return nil
}

// moveFileEx 调 x/sys 已绑定的 MoveFileExW。
func moveFileEx(from, to string, flags uint32) error {
	fromPtr, err := windows.UTF16PtrFromString(from)
	if err != nil {
		return err
	}
	toPtr, err := windows.UTF16PtrFromString(to)
	if err != nil {
		return err
	}
	return windows.MoveFileEx(fromPtr, toPtr, flags)
}

// mapCopyError 把已知 Windows 错误码映射为 Result{status:error, reason}（err=nil）。
func mapCopyError(err error) (CopyFileExResult, error) {
	switch {
	case errors.Is(err, windows.ERROR_SHARING_VIOLATION), errors.Is(err, windows.ERROR_LOCK_VIOLATION):
		return CopyFileExResult{Status: copyStatusError, Reason: copyReasonSharingViolation}, nil
	case errors.Is(err, windows.ERROR_DISK_FULL), errors.Is(err, windows.ERROR_HANDLE_DISK_FULL):
		return CopyFileExResult{Status: copyStatusError, Reason: copyReasonDiskFull}, nil
	case errors.Is(err, windows.ERROR_FILE_NOT_FOUND), errors.Is(err, windows.ERROR_PATH_NOT_FOUND):
		return CopyFileExResult{Status: copyStatusError, Reason: copyReasonSrcNotFound}, nil
	case errors.Is(err, windows.ERROR_ALREADY_EXISTS), errors.Is(err, windows.ERROR_FILE_EXISTS):
		return CopyFileExResult{Status: copyStatusError, Reason: copyReasonDestExists}, nil
	}
	return CopyFileExResult{Status: copyStatusError}, err
}

// cleanupOrphanParts 清同目录残留 <dst>.*.part（判据：.part=未完成，重跑清）。
func cleanupOrphanParts(dst string) {
	dir := filepath.Dir(dst)
	pattern := filepath.Base(dst) + ".*.part"
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		name := e.Name()
		if ok, _ := filepath.Match(pattern, name); ok {
			os.Remove(filepath.Join(dir, name))
		}
	}
}

// randSuffix 生成 8 hex 随机后缀（crypto/rand；失败回退 pid+time）。
func randSuffix() string {
	var b [4]byte
	if _, err := rand.Read(b[:]); err == nil {
		return hex.EncodeToString(b[:])
	}
	return fmt.Sprintf("%08x", uint32(time.Now().UnixNano())^uint32(os.Getpid()))
}
