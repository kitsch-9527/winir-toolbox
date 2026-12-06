package file

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestFileSignature_MissingPath(t *testing.T) {
	_, err := FileSignature(thread(), nil, starlark.Tuple{}, nil)
	if err == nil {
		t.Fatal("expected error for missing path")
	}
	if err != nil && !strings.Contains(err.Error(), "file_signature") {
		t.Errorf("error %q missing 'file_signature' prefix", err)
	}
}

// ── 行为（临时文件）────────────────────────────────────────────────────────

func TestFileSignature_UnsignedFile(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "test.exe")
	os.WriteFile(filePath, []byte("this is not a real PE"), 0644)

	v, err := FileSignature(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("path"), starlark.String(filePath)},
	})
	if err != nil {
		t.Fatalf("FileSignature: %v", err)
	}
	d, ok := v.(*starlark.Dict)
	if !ok {
		t.Fatalf("result = %T, want *starlark.Dict", v)
	}
	if p, _, _ := d.Get(starlark.String("path")); p != starlark.String(filePath) {
		t.Errorf("dict['path'] = %v, want %q", p, filePath)
	}
	if e, _, _ := d.Get(starlark.String("err")); e != nil && e != starlark.None && e != starlark.String("") {
		t.Errorf("dict['err'] = %v, want empty for existing (unsigned) file", e)
	}
	sig, _, _ := d.Get(starlark.String("signature"))
	sigDict, ok := sig.(*starlark.Dict)
	if !ok {
		t.Fatalf("dict['signature'] = %T, want *starlark.Dict", sig)
	}
	sigs, _, _ := sigDict.Get(starlark.String("signatures"))
	if lst, ok := sigs.(*starlark.List); ok && lst.Len() != 0 {
		t.Errorf("signature.signatures len = %d, want 0 (unsigned)", lst.Len())
	}
}

func TestFileSignature_FileNotFound(t *testing.T) {
	// 文件不可达 → 返回一行带 Err，而非中断（与 file.info/process.signature 语义一致）。
	v, err := FileSignature(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("path"), starlark.String("C:\\nonexistent_file_12345.txt")},
	})
	if err != nil {
		t.Fatalf("FileSignature: %v", err)
	}
	d := v.(*starlark.Dict)
	if e, _, _ := d.Get(starlark.String("err")); e == nil || e == starlark.None || e == starlark.String("") {
		t.Error("dict['err'] should be non-empty for nonexistent file")
	}
}

func TestFileSignature_SerializesToDict(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "test.exe")
	os.WriteFile(filePath, []byte("this is not a real PE"), 0644)

	v, err := FileSignature(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("path"), starlark.String(filePath)},
	})
	if err != nil {
		t.Fatalf("FileSignature: %v", err)
	}
	d, ok := v.(*starlark.Dict)
	if !ok {
		t.Fatalf("result = %T, want *starlark.Dict", v)
	}
	for _, key := range []string{"path", "signer", "is_valid", "timestamp", "signature"} {
		if _, found, err := d.Get(starlark.String(key)); err != nil || !found {
			t.Errorf("dict missing json-tag key %q", key)
		}
	}
	if _, found, _ := d.Get(starlark.String("Path")); found {
		t.Error("Go field name \"Path\" should not appear as key")
	}
}
