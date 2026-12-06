package fs

import (
	"os"
	"path/filepath"
	"testing"
)

// 通用目录/路径 helper 测试（io+copy 重设计：copy_test.go 的 CopyFile/DirCopy/
// RemoveEmptyDirs 测试随退役整删，余下 dirutil.go 助手的测试迁此）。

func TestExists(t *testing.T) {
	if !Exists(t.TempDir()) {
		t.Error("Exists should return true for existing dir")
	}
	if Exists(filepath.Join(t.TempDir(), "nonexistent")) {
		t.Error("Exists should return false for nonexistent path")
	}
}

func TestEnsureDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "a", "b", "c")
	if err := EnsureDir(dir); err != nil {
		t.Fatalf("EnsureDir failed: %v", err)
	}
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		t.Fatal("EnsureDir did not create directory")
	}
	if err := EnsureDir(dir); err != nil {
		t.Fatalf("EnsureDir on existing dir failed: %v", err)
	}
}

func TestDirDel(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "todelete")
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "f.txt"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := DirDel(dir); err != nil {
		t.Fatalf("DirDel failed: %v", err)
	}
	if Exists(dir) {
		t.Error("DirDel did not remove directory")
	}
}

func TestResetDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "resetme")
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0755); err != nil {
		t.Fatal(err)
	}

	if err := ResetDir(dir); err != nil {
		t.Fatalf("ResetDir failed: %v", err)
	}
	if !Exists(dir) {
		t.Error("ResetDir should recreate directory")
	}
}
