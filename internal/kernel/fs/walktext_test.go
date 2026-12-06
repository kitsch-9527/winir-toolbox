package fs

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWalkText_EmptyDir(t *testing.T) {
	dir := t.TempDir()

	var buf bytes.Buffer
	err := WalkText(&buf, dir, WalkOpts{})
	if err != nil {
		t.Fatalf("WalkText: %v", err)
	}

	// Should contain the directory name (last segment)
	dirName := filepath.Base(dir)
	got := buf.String()
	if !strings.Contains(got, dirName) {
		t.Errorf("output should contain dir name %q:\n%s", dirName, got)
	}
}

func TestWalkText_SingleFile(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "test.txt"), []byte("hello"), 0644)

	var buf bytes.Buffer
	err := WalkText(&buf, dir, WalkOpts{})
	if err != nil {
		t.Fatalf("WalkText: %v", err)
	}

	got := buf.String()
	if !strings.Contains(got, "test.txt") {
		t.Errorf("output should contain file name:\n%s", got)
	}
}

func TestWalkText_NestedDirs(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "sub1", "sub2"), 0755)
	os.WriteFile(filepath.Join(dir, "sub1", "a.txt"), []byte("a"), 0644)
	os.WriteFile(filepath.Join(dir, "sub1", "sub2", "b.txt"), []byte("b"), 0644)

	var buf bytes.Buffer
	err := WalkText(&buf, dir, WalkOpts{})
	if err != nil {
		t.Fatalf("WalkText: %v", err)
	}

	got := buf.String()
	t.Logf("Tree output:\n%s", got)
	if !strings.Contains(got, "sub1") {
		t.Error("missing sub1")
	}
	if !strings.Contains(got, "sub2") {
		t.Error("missing sub2")
	}
	if !strings.Contains(got, "a.txt") {
		t.Error("missing a.txt")
	}
	if !strings.Contains(got, "b.txt") {
		t.Error("missing b.txt")
	}
}

func TestWalkText_DepthLimit(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "l1", "l2", "l3"), 0755)
	os.WriteFile(filepath.Join(dir, "l1", "l2", "deep.txt"), []byte("d"), 0644)

	// Depth = 1: only root and l1, should NOT see l2 or l3
	var buf bytes.Buffer
	err := WalkText(&buf, dir, WalkOpts{Depth: 1})
	if err != nil {
		t.Fatalf("WalkText: %v", err)
	}

	got := buf.String()
	t.Logf("Depth 1 output:\n%s", got)
	if !strings.Contains(got, "l1") {
		t.Error("depth 1 should show l1")
	}
	if strings.Contains(got, "l2") {
		t.Error("depth 1 should NOT show l2")
	}
	if strings.Contains(got, "l3") {
		t.Error("depth 1 should NOT show l3")
	}
	if strings.Contains(got, "deep.txt") {
		t.Error("depth 1 should NOT show deep.txt (at l2)")
	}
}

func TestWalkText_MaxEntries(t *testing.T) {
	dir := t.TempDir()
	// Create 10 files
	for i := 0; i < 10; i++ {
		os.WriteFile(filepath.Join(dir, fmt.Sprintf("file_%d.txt", i)), []byte("x"), 0644)
	}

	var buf bytes.Buffer
	err := WalkText(&buf, dir, WalkOpts{MaxEntries: 3})
	if err != nil {
		t.Fatalf("WalkText: %v", err)
	}

	got := buf.String()
	t.Logf("MaxEntries 3 output:\n%s", got)
	// Should only show 3 files
	lines := strings.Split(strings.TrimSpace(got), "\n")
	// First line is the root dir, remaining are entries
	entryCount := 0
	for _, line := range lines[1:] {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			entryCount++
		}
	}
	// MaxEntries caps at 3 (plus maybe the "..." line if we add one)
	if entryCount > 4 { // 3 entries + maybe overflow indicator
		t.Errorf("expected ≤4 entry lines (3 capped), got %d:\n%s", entryCount, got)
	}
}

func TestWalkText_DirOnly(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "mydir"), 0755)
	os.WriteFile(filepath.Join(dir, "file.txt"), []byte("x"), 0644)

	var buf bytes.Buffer
	err := WalkText(&buf, dir, WalkOpts{DirOnly: true})
	if err != nil {
		t.Fatalf("WalkText: %v", err)
	}

	got := buf.String()
	t.Logf("DirOnly output:\n%s", got)
	if !strings.Contains(got, "mydir") {
		t.Error("DirOnly should show mydir")
	}
	if strings.Contains(got, "file.txt") {
		t.Error("DirOnly should NOT show file.txt")
	}
}
