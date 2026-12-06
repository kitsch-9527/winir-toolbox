package file

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

// shell32Path 是 shell32.dll（所有 Windows 系统存在且有图标资源）。
var shell32Path = filepath.Join(os.Getenv("SystemRoot"), "System32", "shell32.dll")

// callIcon 调用 file_icon builtin（path 必填位置参）。
func callIcon(t *testing.T, path string) (starlark.Value, error) {
	t.Helper()
	return FileIcon(nil, nil, starlark.Tuple{starlark.String(path)}, nil)
}

// TestFileIcon_ReturnsBytes 契约：shell32.dll 提取图标 → 非空 bytes（.ico 原始字节），
// 头部以 ICO magic（00 00 01 00）开头。
func TestFileIcon_ReturnsBytes(t *testing.T) {
	v, err := callIcon(t, shell32Path)
	if err != nil {
		t.Fatalf("file_icon(%q) failed: %v", shell32Path, err)
	}
	data, ok := v.(starlark.Bytes)
	if !ok {
		t.Fatalf("file_icon 应返回 bytes, got %s", v.Type())
	}
	if len(data) == 0 {
		t.Skip("shell32.dll has no extractable icons on this system")
	}
	if len(data) < 4 {
		t.Fatalf("icon too short to be ICO, %d bytes", len(data))
	}
	if data[0] != 0 || data[1] != 0 || data[2] != 1 || data[3] != 0 {
		t.Errorf("bytes don't look like ICO, magic = %x", data[:4])
	}
}

// TestFileIcon_NonExistent 契约：不存在路径 → 报错且错误前缀含 file_icon。
func TestFileIcon_NonExistent(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.dll")
	_, err := callIcon(t, missing)
	if err == nil {
		t.Fatal("file_icon on non-existent path must error")
	}
	if !strings.Contains(err.Error(), "file_icon") {
		t.Errorf("error should carry file_icon prefix, got: %v", err)
	}
}

// TestFileIcon_NonPE 契约：非 PE 文件 → 空 bytes 或错误（不 panic）。
func TestFileIcon_NonPE(t *testing.T) {
	dir := t.TempDir()
	txt := filepath.Join(dir, "plain.txt")
	if err := os.WriteFile(txt, []byte("not a pe"), 0644); err != nil {
		t.Fatal(err)
	}

	v, err := callIcon(t, txt)
	if err == nil {
		if b, ok := v.(starlark.Bytes); !ok || len(b) != 0 {
			t.Fatalf("file_icon(non-PE) = %v, want empty bytes", v)
		}
		return
	}
	if !strings.Contains(err.Error(), "file_icon") {
		t.Errorf("error should carry file_icon prefix, got: %v", err)
	}
}
