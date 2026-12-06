package filesystem

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

func TestFilesystemTree_MissingPath(t *testing.T) {
	_, err := FilesystemTree(thread(), nil, starlark.Tuple{}, nil)
	if err == nil {
		t.Error("expected error for missing 'path' param")
	}
	if err != nil && !strings.Contains(err.Error(), "filesystem_tree") {
		t.Errorf("error %q missing 'filesystem_tree' prefix", err)
	}
}

// ── text 格式：流式文本（WalkText），错误路径走硬错误 ──────────────────────

func TestFilesystemTree_TextFormat(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("x"), 0644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	v, err := FilesystemTree(thread(), nil,
		starlark.Tuple{starlark.String(dir)},
		[]starlark.Tuple{{starlark.String("format"), starlark.String("text")}})
	if err != nil {
		t.Fatalf("FilesystemTree(text) failed: %v", err)
	}
	s, ok := v.(starlark.String)
	if !ok {
		t.Fatalf("result = %T, want starlark.String", v)
	}
	if !strings.Contains(string(s), "a.txt") {
		t.Errorf("tree text missing file name, got %q", string(s))
	}
}

func TestFilesystemTree_TextNonexistentPath(t *testing.T) {
	_, err := FilesystemTree(thread(), nil,
		starlark.Tuple{starlark.String(`Z:\__nonexistent__`)},
		[]starlark.Tuple{{starlark.String("format"), starlark.String("text")}})
	if err == nil {
		t.Error("expected error for nonexistent path in text mode")
	}
}

// ── json 格式：内存树 dict（Tree 吞读错误，行为与旧 tree.go 一致）───────────

func TestFilesystemTree_JSONFormat(t *testing.T) {
	dir := t.TempDir()
	v, err := FilesystemTree(thread(), nil,
		starlark.Tuple{starlark.String(dir)},
		[]starlark.Tuple{{starlark.String("format"), starlark.String("json")}})
	if err != nil {
		t.Fatalf("FilesystemTree(json) failed: %v", err)
	}
	d, ok := v.(*starlark.Dict)
	if !ok {
		t.Fatalf("result = %T, want *starlark.Dict", v)
	}
	for _, key := range []string{"metadata", "children"} {
		if _, found, gerr := d.Get(starlark.String(key)); gerr != nil || !found {
			t.Errorf("tree dict missing key %q", key)
		}
	}
}
