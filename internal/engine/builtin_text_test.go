package engine

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

// ── 注册 ─────────────────────────────────────────────────────────────────────

// TestTextBuiltins_Registered 契约：层2 文本快捷 builtin（4 项）在
// SetRun/SetEngage 都注册（EngageOnly=false；句柄层已随 io-shrink 退役）。
func TestTextBuiltins_Registered(t *testing.T) {
	names := []string{"file_read_text", "file_read_bytes",
		"file_write_text", "file_write_bytes"}
	for _, n := range names {
		for _, mk := range []func(string) (*StarlarkEnv, error){NewRunEnv, NewStarlarkEnv} {
			env, err := mk("en")
			if err != nil {
				t.Fatalf("env: %v", err)
			}
			if _, ok := env.predeclared[n]; !ok {
				t.Errorf("未注册 %q", n)
			}
		}
	}
}

// ── 快捷 read_text / read_bytes ──────────────────────────────────────────────

// TestFileReadText_Shortcut 契约：read_text auto UTF-8 → str。
func TestFileReadText_Shortcut(t *testing.T) {
	env, _ := NewStarlarkEnv("en")
	path := filepath.Join(t.TempDir(), "f.txt")
	if err := os.WriteFile(path, []byte("hello 中文"), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	v := callBuiltinKw(t, env, "file_read_text", []starlark.Value{starlark.String(path)}, nil)
	if s := string(v.(starlark.String)); s != "hello 中文" {
		t.Errorf("read_text = %q, want %q", s, "hello 中文")
	}
}

// TestFileReadText_GBKFallback 契约：read_text auto GBK 兜底 → 中文。
func TestFileReadText_GBKFallback(t *testing.T) {
	env, _ := NewStarlarkEnv("en")
	path := filepath.Join(t.TempDir(), "f.txt")
	if err := os.WriteFile(path, []byte{0xD6, 0xD0, 0xCE, 0xC4}, 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	v := callBuiltinKw(t, env, "file_read_text", []starlark.Value{starlark.String(path)}, nil)
	if s := string(v.(starlark.String)); s != "中文" {
		t.Errorf("read_text auto gbk = %q, want 中文", s)
	}
}

// TestFileReadText_UTF16LE 契约：read_text auto UTF-16 LE → 文本。
func TestFileReadText_UTF16LE(t *testing.T) {
	env, _ := NewStarlarkEnv("en")
	path := filepath.Join(t.TempDir(), "f.txt")
	if err := os.WriteFile(path, []byte{0xFF, 0xFE, 0x2D, 0x4E}, 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	v := callBuiltinKw(t, env, "file_read_text", []starlark.Value{starlark.String(path)}, nil)
	if string(v.(starlark.String)) != "中" {
		t.Errorf("read_text utf16le = %q, want 中", string(v.(starlark.String)))
	}
}

// TestFileReadText_TooLarge 契约：超 max_size_mb → FILE_TOO_LARGE + params。
// max_size_mb=0 是不限（对齐 filter 契约 ），故用 1MB 限 + >1MB 文件。
func TestFileReadText_TooLarge(t *testing.T) {
	env, _ := NewStarlarkEnv("en")
	path := filepath.Join(t.TempDir(), "f.txt")
	if err := os.WriteFile(path, bytes.Repeat([]byte("x"), 1024*1024+1), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	_, err := callBuiltinKwargs(t, env, "file_read_text",
		[]starlark.Value{starlark.String(path)},
		[]starlark.Tuple{{starlark.String("max_size_mb"), starlark.MakeInt64(1)}})
	if err == nil {
		t.Fatal("超 max_size_mb 应报 FILE_TOO_LARGE")
	}
	if code := structuredCode(err); code != "FILE_TOO_LARGE" {
		t.Fatalf("code = %q, want FILE_TOO_LARGE (err=%v)", code, err)
	}
	var se *StructuredError
	if !errors.As(err, &se) {
		t.Fatalf("err = %T, want *StructuredError", err)
	}
	if se.Params["path"] != path {
		t.Errorf("params.path = %q, want %q", se.Params["path"], path)
	}
	if se.Params["max_size_mb"] != "1" {
		t.Errorf("params.max_size_mb = %q, want 1", se.Params["max_size_mb"])
	}
	if _, ok := se.Params["size_mb"]; !ok {
		t.Errorf("params 缺 size_mb: %v", se.Params)
	}
}

// TestFileReadText_SrcNotFound 契约：源不存在 → 结构化 SRC_NOT_FOUND。
func TestFileReadText_SrcNotFound(t *testing.T) {
	env, _ := NewStarlarkEnv("en")
	_, err := callBuiltinResult(t, env, "file_read_text",
		starlark.String(filepath.Join(t.TempDir(), "nope.txt")))
	if code := structuredCode(err); code != "SRC_NOT_FOUND" {
		t.Fatalf("code = %q, want SRC_NOT_FOUND (err=%v)", code, err)
	}
}

// TestFileReadBytes_Shortcut 契约：read_bytes 原样返回 bytes。
func TestFileReadBytes_Shortcut(t *testing.T) {
	env, _ := NewStarlarkEnv("en")
	path := filepath.Join(t.TempDir(), "f.bin")
	raw := []byte{0x00, 0x01, 0xFE, 0xFF}
	if err := os.WriteFile(path, raw, 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	v := callBuiltinKw(t, env, "file_read_bytes", []starlark.Value{starlark.String(path)}, nil)
	b, ok := v.(starlark.Bytes)
	if !ok {
		t.Fatalf("read_bytes = %T, want starlark.Bytes", v)
	}
	if string(b) != string(raw) {
		t.Errorf("read_bytes = %x, want %x", []byte(b), raw)
	}
}

// TestFileReadBytes_TooLarge 契约：read_bytes 必须有上限（nt51 386 2GB 地址空间）。
func TestFileReadBytes_TooLarge(t *testing.T) {
	env, _ := NewStarlarkEnv("en")
	path := filepath.Join(t.TempDir(), "f.bin")
	if err := os.WriteFile(path, bytes.Repeat([]byte("x"), 1024*1024+1), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	_, err := callBuiltinKwargs(t, env, "file_read_bytes",
		[]starlark.Value{starlark.String(path)},
		[]starlark.Tuple{{starlark.String("max_size_mb"), starlark.MakeInt64(1)}})
	if code := structuredCode(err); code != "FILE_TOO_LARGE" {
		t.Fatalf("code = %q, want FILE_TOO_LARGE (err=%v)", code, err)
	}
}

// ── 快捷 write_text / write_bytes ────────────────────────────────────────────

// TestFileWriteText_Atomic 契约：缺省（append=False）原子 .part+rename，内容对、.part 零残留。
func TestFileWriteText_Atomic(t *testing.T) {
	env, _ := NewStarlarkEnv("en")
	base := t.TempDir()
	final := filepath.Join(base, "out.txt")
	callBuiltinKw(t, env, "file_write_text",
		[]starlark.Value{starlark.String(final), starlark.String("数据123")},
		[]starlark.Tuple{{starlark.String("encoding"), starlark.String("utf8")}})
	data, err := os.ReadFile(final)
	if err != nil {
		t.Fatalf("final 应存在: %v", err)
	}
	if string(data) != "数据123" {
		t.Errorf("final = %q, want 数据123", string(data))
	}
	entries, _ := os.ReadDir(base)
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".part") {
			t.Fatalf("write_text 后残留 .part: %s", e.Name())
		}
	}
}

// TestFileWriteText_GBK 契约：encoding="gbk" 落盘 GBK 字节。
func TestFileWriteText_GBK(t *testing.T) {
	env, _ := NewStarlarkEnv("en")
	path := filepath.Join(t.TempDir(), "out.txt")
	callBuiltinKw(t, env, "file_write_text",
		[]starlark.Value{starlark.String(path), starlark.String("中文")},
		[]starlark.Tuple{{starlark.String("encoding"), starlark.String("gbk")}})
	data, _ := os.ReadFile(path)
	want := []byte{0xD6, 0xD0, 0xCE, 0xC4}
	if string(data) != string(want) {
		t.Errorf("gbk 落盘 = %x, want %x", data, want)
	}
}

// TestFileWriteText_Append 契约：append=True 追加而非覆盖。
func TestFileWriteText_Append(t *testing.T) {
	env, _ := NewStarlarkEnv("en")
	path := filepath.Join(t.TempDir(), "log.txt")
	callBuiltinKw(t, env, "file_write_text",
		[]starlark.Value{starlark.String(path), starlark.String("line1\n")}, nil)
	callBuiltinKw(t, env, "file_write_text",
		[]starlark.Value{starlark.String(path), starlark.String("line2\n")},
		[]starlark.Tuple{{starlark.String("append"), starlark.Bool(true)}})
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if string(data) != "line1\nline2\n" {
		t.Errorf("append 后 = %q, want %q", string(data), "line1\nline2\n")
	}
}

// TestFileWriteText_MkdirNested 契约：write_text 自动创建父目录（对齐退役旧动作 builtin）。
func TestFileWriteText_MkdirNested(t *testing.T) {
	env, _ := NewStarlarkEnv("en")
	path := filepath.Join(t.TempDir(), "sub", "nested", "a.txt")
	callBuiltinKw(t, env, "file_write_text",
		[]starlark.Value{starlark.String(path), starlark.String("hi")}, nil)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if string(data) != "hi" {
		t.Errorf("content = %q, want hi", string(data))
	}
}

// TestFileWriteText_ReturnsNone 契约：write_text 成功返回 None。
func TestFileWriteText_ReturnsNone(t *testing.T) {
	env, _ := NewStarlarkEnv("en")
	path := filepath.Join(t.TempDir(), "out.txt")
	v := callBuiltinKw(t, env, "file_write_text",
		[]starlark.Value{starlark.String(path), starlark.String("x")}, nil)
	if v != starlark.None {
		t.Errorf("write_text = %T, want None", v)
	}
}

// TestFileWriteBytes 契约：write_bytes 原样落盘 bytes。
func TestFileWriteBytes(t *testing.T) {
	env, _ := NewStarlarkEnv("en")
	path := filepath.Join(t.TempDir(), "out.bin")
	raw := []byte{0x00, 0x01, 0xFE}
	callBuiltinKw(t, env, "file_write_bytes",
		[]starlark.Value{starlark.String(path), starlark.Bytes(raw)}, nil)
	data, _ := os.ReadFile(path)
	if string(data) != string(raw) {
		t.Errorf("write_bytes 落盘 = %x, want %x", data, raw)
	}
}
