package stdio

import (
	"fmt"
	"io"
	"os"
	"sync"
	"syscall"
	unicodeutf16 "unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/text/encoding"
	"golang.org/x/text/transform"
)

const (
	enter = "\n"
)

var (
	stdOne   sync.Once
	encoders map[Enc]*encoding.Encoder
	osStdOut io.Writer
	osStdErr io.Writer
)

var kernel32 = syscall.NewLazyDLL("kernel32.dll")
var procWriteConsoleW = kernel32.NewProc("WriteConsoleW")

// consoleWriter 使用 WriteConsoleW 直接输出 Unicode，绕过控制台代码页。
// 此方式与 cmd.exe（.bat）的输出路径一致，确保任何语言均正确显示。
type consoleWriter struct {
	handle syscall.Handle
}

func (w *consoleWriter) Write(p []byte) (int, error) {
	// Decode UTF-8 → runes → UTF-16 → WriteConsoleW.
	// Chunked: WriteConsoleW does not guarantee a single call writes everything
	// (console buffer limits / ~64K units); partial writes must not be reported
	// as full success.
	runes := []rune(string(p))
	if len(runes) == 0 {
		return 0, nil
	}
	const maxChunkRunes = 32 * 1024
	for start := 0; start < len(runes); {
		end := start + maxChunkRunes
		if end > len(runes) {
			end = len(runes)
		}
		utf16buf := unicodeutf16.Encode(runes[start:end])
		var written uint32
		ret, _, err := procWriteConsoleW.Call(
			uintptr(w.handle),
			uintptr(unsafe.Pointer(&utf16buf[0])),
			uintptr(len(utf16buf)),
			uintptr(unsafe.Pointer(&written)),
			0,
		)
		if ret == 0 {
			return 0, err
		}
		if written == 0 {
			return 0, io.ErrShortWrite
		}
		// written 是 UTF-16 单元数（BMP 外字符占 2 单元），换算回 rune 数。
		start += utf16UnitsToRunes(runes[start:end], int(written))
	}
	return len(p), nil
}

// utf16UnitsToRunes 把 UTF-16 单元数换算为消耗的 rune 数（代理对按 2 单元计）。
func utf16UnitsToRunes(runes []rune, units int) int {
	n := 0
	for _, r := range runes {
		if units <= 0 {
			break
		}
		if r > 0xFFFF {
			units -= 2
		} else {
			units--
		}
		n++
	}
	return n
}

// wrapConsole 检测 w 是否为 os.Stdout/os.Stderr 且指向控制台，
// 若是则返回 consoleWriter 替代之，否则返回原 writer。
func wrapConsole(w io.Writer, isStderr bool) io.Writer {
	f, ok := w.(*os.File)
	if !ok {
		return w
	}
	handle := f.Fd()
	var mode uint32
	// 非控制台句柄（pipe/file）→ 不走 WriteConsoleW
	if err := windows.GetConsoleMode(windows.Handle(handle), &mode); err != nil {
		return w
	}
	return &consoleWriter{handle: syscall.Handle(handle)}
}

func initEncoders() {
	osStdOut = wrapConsole(os.Stdout, false)
	osStdErr = wrapConsole(os.Stderr, true)
	// 写侧编码器从单一注册表派生。ReplaceUnsupported 包装集与原写侧
	// 契约逐字节一致：仅 gbk + 五个 cp* 包裹（不支持字符→'?'）；utf8/utf8b/utf16
	// 原样 NewEncoder()（UTF-8/UTF-8-BOM/UTF-16 编码器覆盖全 rune 空间，无需包装）。
	encoders = make(map[Enc]*encoding.Encoder, len(EncodingNames()))
	for _, name := range EncodingNames() {
		enc := LookupEncoding(name)
		switch Enc(name) {
		case utf8, utf8b, utf16:
			encoders[Enc(name)] = enc.NewEncoder()
		default:
			encoders[Enc(name)] = encoding.ReplaceUnsupported(enc.NewEncoder())
		}
	}
}

// consoleWriterFor 检测 w 是否为控制台句柄，若是返回对应的 consoleWriter。
func consoleWriterFor(w io.Writer) io.Writer {
	if _, ok := w.(*consoleWriter); ok {
		return w
	}
	f, ok := w.(*os.File)
	if !ok {
		return nil
	}
	if f != os.Stdout && f != os.Stderr {
		return nil
	}
	var mode uint32
	if windows.GetConsoleMode(windows.Handle(f.Fd()), &mode) != nil {
		return nil
	}
	return &consoleWriter{handle: syscall.Handle(f.Fd())}
}

// EncodingWriter wraps w with the specified encoding; lazily initializes encoders.
// For utf8 encoding (the default), returns w unchanged as a passthrough.
// When w is os.Stdout/os.Stderr pointing to a console terminal, returns a writer
// that uses WriteConsoleW (Unicode direct) instead of WriteFile (CP-dependent).
// This ensures Chinese/Unicode text displays correctly regardless of console CP.
func EncodingWriter(w io.Writer, e Enc) io.Writer {
	stdOne.Do(initEncoders)
	// Console 句柄 → WriteConsoleW 直接输出 Unicode，不做编码转换
	if cw := consoleWriterFor(w); cw != nil {
		return cw
	}
	if e == utf8 {
		return w
	}
	enc := encoders[e]
	if enc == nil {
		return w
	}
	return transform.NewWriter(w, enc)
}

// GBKWriter wraps w with GBK encoding; lazily initializes encoders.
// Deprecated: Use EncodingWriter(w, gbk) instead.
func GBKWriter(w io.Writer) io.Writer {
	return EncodingWriter(w, gbk)
}

// SetOutput overrides the standard output writer (for testing).
func SetOutput(w io.Writer) {
	stdOne.Do(initEncoders)
	osStdOut = w
}

// SetErrOutput overrides the standard error writer (for testing).
func SetErrOutput(w io.Writer) {
	stdOne.Do(initEncoders)
	osStdErr = w
}

func toEncoding(e Enc) *encoding.Encoder {
	encoder := encoders[e]
	if encoder != nil {
		return encoder
	}
	return encoders[utf8]
}

func outEnc(e Enc) io.Writer {
	stdOne.Do(initEncoders)
	// Console 句柄直接输出 Unicode，跳过编码转换
	if _, ok := osStdOut.(*consoleWriter); ok {
		return osStdOut
	}
	return transform.NewWriter(osStdOut, toEncoding(e))
}

func errEnc(e Enc) io.Writer {
	stdOne.Do(initEncoders)
	if _, ok := osStdErr.(*consoleWriter); ok {
		return osStdErr
	}
	return transform.NewWriter(osStdErr, toEncoding(e))
}

// Out writes to stdout using encoding e.
func Out(e Enc, a ...any) error {
	_, err := fmt.Fprint(outEnc(e), a...)
	if err != nil {
		return err
	}
	return nil
}

// Outln writes to stdout using encoding e with a trailing newline.
func Outln(e Enc, a ...any) error {
	_, err := fmt.Fprintln(outEnc(e), a...)
	if err != nil {
		return err
	}
	return nil
}

// OutF writes formatted output to stdout using encoding e.
func OutF(e Enc, format string, a ...any) error {
	_, err := fmt.Fprintf(outEnc(e), format, a...)
	if err != nil {
		return err
	}
	return nil
}

// OutFln writes formatted output plus a newline to stdout using encoding e.
func OutFln(e Enc, format string, a ...any) error {
	_, err := fmt.Fprintf(outEnc(e), format+enter, a...)
	if err != nil {
		return err
	}
	return nil
}

// Err writes to stderr using encoding e.
func Err(e Enc, a ...any) error {
	_, err := fmt.Fprint(errEnc(e), a...)
	if err != nil {
		return err
	}
	return nil
}

// Errln writes to stderr using encoding e with a trailing newline.
func Errln(e Enc, a ...any) error {
	_, err := fmt.Fprintln(errEnc(e), a...)
	if err != nil {
		return err
	}
	return nil
}

// ErrF writes formatted output to stderr using encoding e.
func ErrF(e Enc, format string, a ...any) error {
	_, err := fmt.Fprintf(errEnc(e), format, a...)
	if err != nil {
		return err
	}
	return nil
}

// ErrFln writes formatted output plus a newline to stderr using encoding e.
func ErrFln(e Enc, format string, a ...any) error {
	_, err := fmt.Fprintf(errEnc(e), format+enter, a...)
	if err != nil {
		return err
	}
	return nil
}
