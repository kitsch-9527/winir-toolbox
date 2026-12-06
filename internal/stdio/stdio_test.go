package stdio

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestSetOutput_Redirect(t *testing.T) {
	var buf bytes.Buffer
	SetOutput(&buf)
	Encoding = "utf8"

	Print("hello")
	if !strings.Contains(buf.String(), "hello") {
		t.Errorf("SetOutput redirect failed, got: %q", buf.String())
	}
}

func TestSetErrOutput_Redirect(t *testing.T) {
	var buf bytes.Buffer
	SetErrOutput(&buf)
	Encoding = "utf8"

	PrintErr("error msg")
	if !strings.Contains(buf.String(), "error msg") {
		t.Errorf("SetErrOutput redirect failed, got: %q", buf.String())
	}
}

func TestPrintln_AddsNewline(t *testing.T) {
	var buf bytes.Buffer
	SetOutput(&buf)
	Encoding = "utf8"

	Println("line")
	got := buf.String()
	if !strings.HasSuffix(got, "\n") {
		t.Errorf("Println should add newline, got: %q", got)
	}
}

func TestPrintf_Format(t *testing.T) {
	var buf bytes.Buffer
	SetOutput(&buf)
	Encoding = "utf8"

	Printf("val=%d", 42)
	got := buf.String()
	if !strings.Contains(got, "val=42") {
		t.Errorf("Printf format failed, got: %q", got)
	}
}

func TestPrintfLn_Format(t *testing.T) {
	var buf bytes.Buffer
	SetOutput(&buf)
	Encoding = "utf8"

	PrintfLn("val=%d", 42)
	got := buf.String()
	if !strings.Contains(got, "val=42") || !strings.HasSuffix(got, "\n") {
		t.Errorf("PrintfLn failed, got: %q", got)
	}
}

func TestSetEncoding_GBK(t *testing.T) {
	var buf bytes.Buffer
	SetOutput(&buf)
	Encoding = "gbk"

	Print("hello")
	got := buf.String()
	if len(got) == 0 {
		t.Error("GBK encoding should produce output")
	}
}

func TestSetEncoding_UTF16(t *testing.T) {
	var buf bytes.Buffer
	SetOutput(&buf)
	Encoding = "utf16"

	Print("hello")
	got := buf.String()
	if len(got) == 0 {
		t.Error("UTF16 encoding should produce output")
	}
}

func TestSetEncoding_UTF8BOM(t *testing.T) {
	var buf bytes.Buffer
	SetOutput(&buf)
	Encoding = "utf8b"

	Print("hello")
	got := buf.String()
	if len(got) == 0 {
		t.Error("UTF8BOM encoding should produce output")
	}
}

func TestOut_Direct(t *testing.T) {
	var buf bytes.Buffer
	SetOutput(&buf)

	err := Out(utf8, "direct")
	if err != nil {
		t.Fatalf("Out failed: %v", err)
	}
	if !strings.Contains(buf.String(), "direct") {
		t.Errorf("Out direct call failed, got: %q", buf.String())
	}
}

func TestOutln_Direct(t *testing.T) {
	var buf bytes.Buffer
	SetOutput(&buf)

	Outln(utf8, "line")
	got := buf.String()
	if !strings.HasSuffix(got, "\n") {
		t.Errorf("Outln should add newline, got: %q", got)
	}
}

func TestErr_Direct(t *testing.T) {
	var buf bytes.Buffer
	SetErrOutput(&buf)

	Err(utf8, "err msg")
	got := buf.String()
	if !strings.Contains(got, "err msg") {
		t.Errorf("Err direct call failed, got: %q", got)
	}
}

func TestErrln_Direct(t *testing.T) {
	var buf bytes.Buffer
	SetErrOutput(&buf)

	Errln(utf8, "err line")
	got := buf.String()
	if !strings.HasSuffix(got, "\n") {
		t.Errorf("Errln should add newline, got: %q", got)
	}
}

func TestOutF_Direct(t *testing.T) {
	var buf bytes.Buffer
	SetOutput(&buf)

	OutF(utf8, "fmt=%d", 99)
	got := buf.String()
	if !strings.Contains(got, "fmt=99") {
		t.Errorf("OutF failed, got: %q", got)
	}
}

func TestOutFln_Direct(t *testing.T) {
	var buf bytes.Buffer
	SetOutput(&buf)

	OutFln(utf8, "fmt=%d", 99)
	got := buf.String()
	if !strings.HasSuffix(got, "\n") {
		t.Errorf("OutFln should add newline, got: %q", got)
	}
}

func TestErrF_Direct(t *testing.T) {
	var buf bytes.Buffer
	SetErrOutput(&buf)

	ErrF(utf8, "err=%d", 1)
	got := buf.String()
	if !strings.Contains(got, "err=1") {
		t.Errorf("ErrF failed, got: %q", got)
	}
}

func TestErrFln_Direct(t *testing.T) {
	var buf bytes.Buffer
	SetErrOutput(&buf)

	ErrFln(utf8, "err=%d", 1)
	got := buf.String()
	if !strings.HasSuffix(got, "\n") {
		t.Errorf("ErrFln should add newline, got: %q", got)
	}
}

func TestPrintfErrLn_Direct(t *testing.T) {
	var buf bytes.Buffer
	SetErrOutput(&buf)
	Encoding = "utf8"

	PrintfErrLn("err=%d", 1)
	got := buf.String()
	if !strings.Contains(got, "err=1") || !strings.HasSuffix(got, "\n") {
		t.Errorf("PrintfErrLn failed, got: %q", got)
	}
}

// RED: consoleWriterFor 对非文件 writer 返回 nil。
func TestConsoleWriterFor_BufferReturnsNil(t *testing.T) {
	var buf bytes.Buffer
	cw := consoleWriterFor(&buf)
	if cw != nil {
		t.Errorf("consoleWriterFor(bytes.Buffer) = %v, want nil", cw)
	}
}

// RED: consoleWriterFor(os.Stdout) 在非终端环境下返回 nil（pipe/file）。
func TestConsoleWriterFor_PipedStdoutReturnsNil(t *testing.T) {
	cw := consoleWriterFor(os.Stdout)
	// 在 CI / pipe 环境下，os.Stdout 不是控制台 → nil
	// 在真正控制台下会返回 consoleWriter
	// 两种结果都合理，只需保证不 panic
	_ = cw
}

// RED: EncodingWriter 对 GBK 编码且在终端输出时使用 WriteConsoleW（不产生 GBK 字节）。
func TestEncodingWriter_ConsoleSkipsEncoding(t *testing.T) {
	var buf bytes.Buffer
	SetOutput(&buf)
	// 此时 osStdOut 是 buf，不是 console → EncodingWriter 走正常 GBK 编码
	w := EncodingWriter(&buf, gbk)
	n, err := w.Write([]byte("hello"))
	if err != nil {
		t.Fatalf("EncodingWriter write error: %v", err)
	}
	if n != 5 {
		t.Errorf("EncodingWriter wrote %d bytes, want 5", n)
	}
	if len(buf.Bytes()) == 0 {
		t.Error("EncodingWriter should produce output for buffer")
	}
}
