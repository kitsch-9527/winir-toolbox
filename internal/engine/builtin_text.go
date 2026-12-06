package engine

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"go.starlark.net/starlark"
	"golang.org/x/sys/windows"
	"golang.org/x/text/encoding"

	"github.com/kitsch-9527/winir-toolbox/internal/common/textenc"
)

// ── io 快捷函数（分名而非 mode 隐式 text/bytes）──────────────
//
// 4 builtin：file_read_text / file_read_bytes / file_write_text / file_write_bytes。
// 快捷 = 内部 open + 全读/全写 + close（无句柄泄漏）。read_text/read_bytes 必须有
// max_size_mb 上限（nt51 386 地址空间 2GB，8GB 文件直接 OOM 崩整场）；超限 →
// FILE_TOO_LARGE（params {path, size_mb, max_size_mb}）。
// write w = 原子 .part+rename（writeFileAtomic；.part 机制随句柄层退役归快捷写侧）；
// 写编码经 encoding.ReplaceUnsupported
// （对齐 stdio 写侧集合，不支持字符替换为 '?' 而非硬失败）。

// fileReadTextLimitMB 是 read_text/read_bytes 的缺省上限（草案 10MB）。
const fileReadTextLimitMB int64 = 10

// ── file_read_text ───────────────────────────────────────────────────────────

// starlarkFileReadText 读文本快捷。
//
//	file_read_text(path, encoding="auto", max_size_mb=10) -> str
//
// auto GBK 兜底时经 thread.Print 输出 encoding_fallback 警告（不静默，可审计）。
func (env *StarlarkEnv) starlarkFileReadText(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var path starlark.String
	encName := starlark.String("auto")
	maxMB := fileReadTextLimitMB
	if err := starlark.UnpackArgs("file_read_text", args, kwargs,
		"path", &path, "encoding?", &encName, "max_size_mb?", &maxMB); err != nil {
		return starlark.None, err
	}
	p := string(path)
	data, err := readFileLimited(p, maxMB)
	if err != nil {
		return starlark.None, err
	}
	s, warnings, err := textenc.Decode(data, string(encName), "replace")
	if err != nil {
		return starlark.None, fmt.Errorf("file_read_text: %w", err)
	}
	for _, w := range warnings {
		thread.Print(thread, "warning: "+w+": guessed encoding (may garble)")
	}
	return starlark.String(s), nil
}

// ── file_read_bytes ──────────────────────────────────────────────────────────

// starlarkFileReadBytes 读字节快捷。
//
//	file_read_bytes(path, max_size_mb=10) -> bytes
func (env *StarlarkEnv) starlarkFileReadBytes(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var path starlark.String
	maxMB := fileReadTextLimitMB
	if err := starlark.UnpackArgs("file_read_bytes", args, kwargs,
		"path", &path, "max_size_mb?", &maxMB); err != nil {
		return starlark.None, err
	}
	data, err := readFileLimited(string(path), maxMB)
	if err != nil {
		return starlark.None, err
	}
	return starlark.Bytes(data), nil
}

// readFileLimited 读文件 + 上限检查（源不存在 → SRC_NOT_FOUND）。
// 先用 Stat 拒绝超限文件，避免 os.ReadFile 先把整个大文件读进 386 的地址空间；
// 读取时再用 LimitReader 兜住 stat 与 read 之间文件变大的情况。
func readFileLimited(path string, maxMB int64) ([]byte, error) {
	var limit int64
	if maxMB > 0 {
		limit = maxMB * 1024 * 1024
	}
	fi, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, NewStructuredError("SRC_NOT_FOUND", "runtime",
				map[string]string{"path": path})
		}
		return nil, fmt.Errorf("file read: %w", err)
	}
	if limit > 0 && fi.Size() > limit {
		return nil, fileTooLargeError(path, fi.Size(), maxMB)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("file read: %w", err)
	}
	defer f.Close()

	var data []byte
	if limit > 0 {
		data, err = io.ReadAll(io.LimitReader(f, limit+1))
	} else {
		data, err = io.ReadAll(f)
	}
	if err != nil {
		return nil, fmt.Errorf("file read: %w", err)
	}
	if limit > 0 && int64(len(data)) > limit {
		return nil, fileTooLargeError(path, int64(len(data)), maxMB)
	}
	return data, nil
}

// fileTooLargeError 构造 FILE_TOO_LARGE 结构化错误。
func fileTooLargeError(path string, size int64, maxMB int64) error {
	return NewStructuredError("FILE_TOO_LARGE", "usage", map[string]string{
		"path":        path,
		"size_mb":     strconv.FormatFloat(float64(size)/1048576, 'f', 2, 64),
		"max_size_mb": strconv.FormatInt(maxMB, 10),
	})
}

// ── file_write_text / file_write_bytes ───────────────────────────────────────

// starlarkFileWriteText 写文本快捷。
//
//	file_write_text(path, content, encoding="utf8", append=False) -> None
//
// append=False：原子 .part+rename 覆盖写；append=True：O_APPEND 直开追加（非原子，
// 日志流式用）。两者都先 MkdirAll 父目录。写编码经 encoding.ReplaceUnsupported
// （不支持字符 → '?'，不硬失败）。
func (env *StarlarkEnv) starlarkFileWriteText(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var path, content, encName starlark.String
	encName = starlark.String("utf8")
	appendMode := false
	if err := starlark.UnpackArgs("file_write_text", args, kwargs,
		"path", &path, "content", &content, "encoding?", &encName, "append?", &appendMode); err != nil {
		return starlark.None, err
	}
	e := textenc.Lookup(string(encName))
	if e == nil {
		return starlark.None, fmt.Errorf("file_write_text: unknown encoding %q", string(encName))
	}
	out, err := encoding.ReplaceUnsupported(e.NewEncoder()).Bytes([]byte(string(content)))
	if err != nil {
		return starlark.None, fmt.Errorf("file_write_text: encode: %w", err)
	}
	if err := writeFileShortcut(string(path), out, appendMode); err != nil {
		return starlark.None, err
	}
	return starlark.None, nil
}

// starlarkFileWriteBytes 写字节快捷。
//
//	file_write_bytes(path, content) -> None
func (env *StarlarkEnv) starlarkFileWriteBytes(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var path starlark.String
	var content starlark.Value
	if err := starlark.UnpackArgs("file_write_bytes", args, kwargs,
		"path", &path, "content", &content); err != nil {
		return starlark.None, err
	}
	var buf []byte
	switch d := content.(type) {
	case starlark.Bytes:
		buf = []byte(d)
	case starlark.String:
		buf = []byte(string(d))
	default:
		return starlark.None, fmt.Errorf("file_write_bytes: content = %s, want bytes or string", content.Type())
	}
	if err := writeFileShortcut(string(path), buf, false); err != nil {
		return starlark.None, err
	}
	return starlark.None, nil
}

// writeFileShortcut 快捷写：先 MkdirAll 父目录（对齐退役旧动作 builtin 的自动建目录语义）；
// append=false 原子 .part+rename 覆盖 / true O_APPEND 直开追加（非原子，日志流式用）。
func writeFileShortcut(final string, data []byte, appendMode bool) error {
	if err := os.MkdirAll(filepath.Dir(final), 0755); err != nil {
		return fmt.Errorf("file write: mkdir %s: %w", filepath.Dir(final), err)
	}
	if appendMode {
		f, err := os.OpenFile(final, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return fmt.Errorf("file write: %w", err)
		}
		if _, err := f.Write(data); err != nil {
			f.Close()
			return fmt.Errorf("file write: %w", err)
		}
		if err := f.Close(); err != nil {
			return fmt.Errorf("file write: close: %w", err)
		}
		return nil
	}
	return writeFileAtomic(final, data)
}

// writeFileAtomic 原子覆盖写：<final>.<rand>.part → MoveFileEx REPLACE_EXISTING。
// 清同 basename 孤儿 .part（重跑清残留）。
func writeFileAtomic(final string, data []byte) error {
	cleanupOrphanParts(final)
	part := final + "." + randSuffix() + ".part"
	if err := os.WriteFile(part, data, 0644); err != nil {
		os.Remove(part)
		return fmt.Errorf("file write: %w", err)
	}
	if err := moveFileEx(part, final, windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH); err != nil {
		os.Remove(part)
		return fmt.Errorf("file write: rename: %w", err)
	}
	return nil
}

// ── .part / rename 辅助（原 io 句柄层， io-shrink 后归快捷写侧）──────

// cleanupOrphanParts 清同目录残留 <final>.*.part（重跑清孤儿）。
func cleanupOrphanParts(final string) {
	dir := filepath.Dir(final)
	pattern := filepath.Base(final) + ".*.part"
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if ok, _ := filepath.Match(pattern, e.Name()); ok {
			os.Remove(filepath.Join(dir, e.Name()))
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

// moveFileEx 调 x/sys 已绑定的 MoveFileExW（from→to，按 flags 决定覆盖与否）。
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
