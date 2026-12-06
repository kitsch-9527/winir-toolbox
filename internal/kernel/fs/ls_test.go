package fs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestListDir(t *testing.T) {
	dir := t.TempDir()

	if err := os.WriteFile(filepath.Join(dir, "file1.txt"), []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "subdir"), 0755); err != nil {
		t.Fatal(err)
	}

	entries, err := ListDir(dir, false)
	if err != nil {
		t.Fatalf("ListDir failed: %v", err)
	}

	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}

	hasDir := false
	hasFile := false
	for _, e := range entries {
		if e.Name == "subdir" && e.IsDir {
			hasDir = true
		}
		if e.Name == "file1.txt" && !e.IsDir && e.Size == 5 {
			hasFile = true
		}
	}
	if !hasDir {
		t.Error("subdir entry not found")
	}
	if !hasFile {
		t.Error("file1.txt entry not found")
	}
}

func TestListDir_NonExistent(t *testing.T) {
	_, err := ListDir(filepath.Join(t.TempDir(), "nonexistent"), false)
	if err == nil {
		t.Fatal("expected error for nonexistent directory")
	}
}

func TestListDir_EmptyDir(t *testing.T) {
	entries, err := ListDir(t.TempDir(), false)
	if err != nil {
		t.Fatalf("ListDir failed: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("expected 0 entries, got %d", len(entries))
	}
}

func TestGetPermissions_Dir(t *testing.T) {
	info, err := os.Stat(t.TempDir())
	if err != nil {
		t.Fatalf("Stat failed: %v", err)
	}
	perm := getPermissions(info)
	if len(perm) != 10 || perm[0] != 'd' {
		t.Errorf("getPermissions for dir: got %q, want dir prefix 'd'", perm)
	}
}

func TestGetPermissions_File(t *testing.T) {
	f := filepath.Join(t.TempDir(), "test.txt")
	os.WriteFile(f, []byte("data"), 0644)
	info, err := os.Stat(f)
	if err != nil {
		t.Fatalf("Stat failed: %v", err)
	}
	perm := getPermissions(info)
	if len(perm) != 10 || perm[0] != '-' {
		t.Errorf("getPermissions for file: got %q, want file prefix '-'", perm)
	}
}

func TestGetOwner_NotEmpty(t *testing.T) {
	owner := getOwner()
	if owner == "" {
		t.Error("getOwner() returned empty string")
	}
}

func TestDirDel_NonExistent(t *testing.T) {
	if err := DirDel(filepath.Join(t.TempDir(), "nonexistent")); err != nil {
		t.Errorf("DirDel on non-existent should succeed, got: %v", err)
	}
}

func TestEnsureDir_FileConflict(t *testing.T) {
	f := filepath.Join(t.TempDir(), "file")
	os.WriteFile(f, []byte("data"), 0644)
	if err := EnsureDir(f); err == nil {
		t.Error("EnsureDir on file should error")
	}
}

func TestResetDir_NonExistent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "brandnew")
	if err := ResetDir(dir); err != nil {
		t.Fatalf("ResetDir non-existent failed: %v", err)
	}
	if !Exists(dir) {
		t.Error("ResetDir should create new directory")
	}
}
