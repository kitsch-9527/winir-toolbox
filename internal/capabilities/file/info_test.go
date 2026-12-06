package file

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

func thread() *starlark.Thread { return &starlark.Thread{Name: "test"} }

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestFileInfo_MissingPath(t *testing.T) {
	_, err := FileInfo(thread(), nil, starlark.Tuple{}, nil)
	if err == nil {
		t.Fatal("expected error for missing path")
	}
	if err != nil && !strings.Contains(err.Error(), "file_info") {
		t.Errorf("error %q missing 'file_info' prefix", err)
	}
}

// ── 行为（临时文件）────────────────────────────────────────────────────────

func TestFileInfo_ReturnsList(t *testing.T) {
	dir := t.TempDir()
	exePath := filepath.Join(dir, "test.exe")
	os.WriteFile(exePath, []byte("this is not a real PE"), 0644)

	v, err := FileInfo(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("path"), starlark.String(exePath)},
		{starlark.String("sha1"), starlark.True},
		{starlark.String("signature"), starlark.True},
	})
	if err != nil {
		t.Fatalf("FileInfo: %v", err)
	}
	lst, ok := v.(*starlark.List)
	if !ok {
		t.Fatalf("result = %T, want *starlark.List", v)
	}
	if lst.Len() != 1 {
		t.Fatalf("got %d rows, want 1", lst.Len())
	}
	row, ok := lst.Index(0).(*starlark.Dict)
	if !ok {
		t.Fatalf("row type = %T, want *starlark.Dict", lst.Index(0))
	}
	if ex, _, _ := row.Get(starlark.String("exists")); ex != starlark.True {
		t.Error("row['exists'] = false, want true")
	}
	// Serialized keys follow json tags (incl. @sha1 from the wrapper).
	for _, key := range []string{"exists", "path", "size", "size_kb", "company", "version", "description", "sha1", "@sha1", "signature", "file_times", "icon_file"} {
		if _, found, err := row.Get(starlark.String(key)); err != nil || !found {
			t.Errorf("row missing json-tag key %q", key)
		}
	}
	if _, found, _ := row.Get(starlark.String("Path")); found {
		t.Error("Go field name \"Path\" should not appear as key")
	}
}

// 默认参数（sha1/signature=false）：SHA1/@sha1 恒有键但值为空（structToDict 忽略 omitempty），
// signature 为空对象。exists/version/company/description 仍算（便宜，恒算）。
func TestFileInfo_DefaultOptsSkipSHA1Signature(t *testing.T) {
	dir := t.TempDir()
	exePath := filepath.Join(dir, "test.exe")
	os.WriteFile(exePath, []byte("this is not a real PE"), 0644)

	v, err := FileInfo(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("path"), starlark.String(exePath)},
	})
	if err != nil {
		t.Fatalf("FileInfo: %v", err)
	}
	row := v.(*starlark.List).Index(0).(*starlark.Dict)
	// sha1/@sha1 恒有键但应为空串（未计算）
	for _, key := range []string{"sha1", "@sha1"} {
		val, found, _ := row.Get(starlark.String(key))
		if !found {
			t.Errorf("default opts: key %q should be present (structToDict ignores omitempty)", key)
			continue
		}
		if s, ok := val.(starlark.String); !ok || string(s) != "" {
			t.Errorf("default opts: key %q = %v, want empty string", key, val)
		}
	}
	if ex, _, _ := row.Get(starlark.String("exists")); ex != starlark.True {
		t.Error("row['exists'] = false, want true (exists always computed)")
	}
	// signature 恒有键，但应为空对象（signatures 空列表、signing_time 空）
	sig, found, _ := row.Get(starlark.String("signature"))
	if !found {
		t.Fatal("row missing signature key (no omitempty)")
	}
	sd, ok := sig.(*starlark.Dict)
	if !ok {
		t.Fatalf("signature type = %T, want *starlark.Dict", sig)
	}
	n, found, _ := sd.Get(starlark.String("signatures"))
	if !found {
		t.Fatal("signature.signatures key missing")
	}
	if lst, ok := n.(*starlark.List); ok && lst.Len() != 0 {
		t.Errorf("signature.signatures should be empty when signature=false, got len %d", lst.Len())
	}
}

func TestFileInfo_FileNotFound(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "nonexistent.txt")

	v, err := FileInfo(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("path"), starlark.String(missing)},
	})
	if err != nil {
		t.Fatalf("FileInfo: %v", err)
	}
	lst := v.(*starlark.List)
	if lst.Len() != 1 {
		t.Fatalf("got %d rows, want 1", lst.Len())
	}
	row := lst.Index(0).(*starlark.Dict)
	if ex, _, _ := row.Get(starlark.String("exists")); ex != starlark.False {
		t.Error("row['exists'] = true, want false for missing file")
	}
	if p, _, _ := row.Get(starlark.String("path")); p != starlark.String(missing) {
		t.Errorf("row['path'] = %v, want %q", p, missing)
	}
}
