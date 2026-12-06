package zip

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

func thread() *starlark.Thread { return &starlark.Thread{Name: "test"} }

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestZipPack_MissingSource(t *testing.T) {
	_, err := ZipPack(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("target"), starlark.String("out.zip")},
	})
	if err == nil {
		t.Fatal("expected error for missing source")
	}
	if err != nil && !strings.Contains(err.Error(), "zip_pack") {
		t.Errorf("error %q missing 'zip_pack' prefix", err)
	}
}

func TestZipPack_MissingTarget(t *testing.T) {
	_, err := ZipPack(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("source"), starlark.String("somedir")},
	})
	if err == nil {
		t.Fatal("expected error for missing target")
	}
}

// ── 行为（临时目录）────────────────────────────────────────────────────────

func TestZipPack_Basic(t *testing.T) {
	dir := t.TempDir()
	srcDir := filepath.Join(dir, "src")
	os.MkdirAll(srcDir, 0755)
	os.WriteFile(filepath.Join(srcDir, "a.txt"), []byte("hello"), 0644)
	os.WriteFile(filepath.Join(srcDir, "b.txt"), []byte("world"), 0644)
	target := filepath.Join(dir, "out.zip")

	v, err := ZipPack(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("source"), starlark.String(srcDir)},
		{starlark.String("target"), starlark.String(target)},
	})
	if err != nil {
		t.Fatalf("ZipPack: %v", err)
	}
	if s, ok := starlark.AsString(v); !ok || s != target {
		t.Errorf("result = %v, want %q", v, target)
	}
	if _, err := os.Stat(target); err != nil {
		t.Errorf("zip file not created: %v", err)
	}
}

func TestZipPack_CleanupSource(t *testing.T) {
	dir := t.TempDir()
	srcDir := filepath.Join(dir, "src")
	os.MkdirAll(srcDir, 0755)
	os.WriteFile(filepath.Join(srcDir, "a.txt"), []byte("hello"), 0644)
	target := filepath.Join(dir, "out.zip")

	_, err := ZipPack(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("source"), starlark.String(srcDir)},
		{starlark.String("target"), starlark.String(target)},
		{starlark.String("cleanup_source"), starlark.True},
	})
	if err != nil {
		t.Fatalf("ZipPack: %v", err)
	}
	if _, err := os.Stat(srcDir); !os.IsNotExist(err) {
		t.Error("expected source dir to be removed after cleanup")
	}
}
