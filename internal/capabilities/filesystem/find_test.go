package filesystem

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

func TestFilesystemFind_MissingArgs(t *testing.T) {
	_, err := FilesystemFind(thread(), nil, starlark.Tuple{}, nil)
	if err == nil {
		t.Error("expected error for missing 'root'/'pattern'")
	}
	if err != nil && !strings.Contains(err.Error(), "filesystem_find") {
		t.Errorf("error %q missing 'filesystem_find' prefix", err)
	}
}

func TestFilesystemFind_ReturnsMatches(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.log"), []byte("x"), 0644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("x"), 0644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	v, err := FilesystemFind(thread(), nil,
		starlark.Tuple{starlark.String(dir), starlark.String("*.log")}, nil)
	if err != nil {
		t.Fatalf("FilesystemFind failed: %v", err)
	}
	s, ok := v.(starlark.String)
	if !ok {
		t.Fatalf("result = %T, want starlark.String", v)
	}
	if !strings.Contains(string(s), "a.log") {
		t.Errorf("find result missing a.log, got %q", string(s))
	}
	if strings.Contains(string(s), "b.txt") {
		t.Errorf("find result should exclude b.txt, got %q", string(s))
	}
}
