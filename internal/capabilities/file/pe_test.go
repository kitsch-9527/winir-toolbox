package file

import (
	"os"
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

func TestFilePe_MissingPath(t *testing.T) {
	_, err := FilePe(thread(), nil, starlark.Tuple{}, nil)
	if err == nil || !strings.Contains(err.Error(), "file_pe") {
		t.Errorf("error %q missing 'file_pe' prefix", err)
	}
}

// TestFilePe_OnSelf：活体验证——测试二进制自身就是 PE，解析字段自洽。
func TestFilePe_OnSelf(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Skip("no executable path")
	}
	v, err := FilePe(thread(), nil, starlark.Tuple{starlark.String(exe)}, nil)
	if err != nil {
		t.Fatalf("FilePe(%s): %v", exe, err)
	}
	d := v.(*starlark.Dict)
	get := func(key string) starlark.Value {
		val, found, _ := d.Get(starlark.String(key))
		if !found {
			t.Fatalf("dict missing %q key", key)
		}
		return val
	}
	if exists := get("exists").(starlark.Bool); !bool(exists) {
		t.Error("exists = false, want true (self binary is a PE)")
	}
	if m := string(get("machine").(starlark.String)); m == "" {
		t.Error("machine empty, want x86/x64/...")
	}
	sects := get("sections").(*starlark.List)
	if sects.Len() < 1 {
		t.Error("sections empty, want >= 1")
	}
}

// TestFilePe_OnNonPE：非 PE 文件 → err 字段承载失败（不硬错误契约）。
func TestFilePe_OnNonPE(t *testing.T) {
	v, err := FilePe(thread(), nil, starlark.Tuple{starlark.String("go.mod")}, nil)
	if err != nil {
		t.Fatalf("FilePe(go.mod) hard error: %v", err)
	}
	d := v.(*starlark.Dict)
	errVal, _, _ := d.Get(starlark.String("err"))
	if s := string(errVal.(starlark.String)); s == "" {
		t.Error("err field empty for non-PE file, want parse error text")
	}
}
