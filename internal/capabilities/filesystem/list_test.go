package filesystem

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

func thread() *starlark.Thread { return &starlark.Thread{Name: "test"} }

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestFilesystemList_MissingPath(t *testing.T) {
	_, err := FilesystemList(thread(), nil, starlark.Tuple{}, nil)
	if err == nil {
		t.Error("expected error for missing 'path' param")
	}
	if err != nil && !strings.Contains(err.Error(), "filesystem_list") {
		t.Errorf("error %q missing 'filesystem_list' prefix", err)
	}
}

func TestFilesystemList_NonexistentPath(t *testing.T) {
	_, err := FilesystemList(thread(), nil,
		starlark.Tuple{starlark.String(`Z:\__nonexistent__`)}, nil)
	if err == nil {
		t.Error("expected error for nonexistent path")
	}
	if err != nil && !strings.Contains(err.Error(), "filesystem_list") {
		t.Errorf("error %q missing 'filesystem_list' prefix", err)
	}
}

// ── 行为（真实目录）────────────────────────────────────────────────────────

func TestFilesystemList_ReturnsList(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("x"), 0644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	v, err := FilesystemList(thread(), nil, starlark.Tuple{starlark.String(dir)}, nil)
	if err != nil {
		t.Fatalf("FilesystemList failed: %v", err)
	}
	lst, ok := v.(*starlark.List)
	if !ok {
		t.Fatalf("result = %T, want *starlark.List", v)
	}
	if lst.Len() == 0 {
		t.Fatal("expected at least 1 entry")
	}
	if _, ok := lst.Index(0).(*starlark.Dict); !ok {
		t.Errorf("entry[0] = %T, want *starlark.Dict", lst.Index(0))
	}
}
