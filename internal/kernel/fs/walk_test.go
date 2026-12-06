package fs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// ── Helpers ──────────────────────────────────────────────────────────────

// mkFile 创建文件并设置 mtime（mtime.IsZero() 时不设置）。
func mkFile(t *testing.T, path string, size int64, mtime time.Time) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if size > 0 {
		if err := f.Truncate(size); err != nil {
			f.Close()
			t.Fatal(err)
		}
	}
	f.Close()
	if !mtime.IsZero() {
		if err := os.Chtimes(path, mtime, mtime); err != nil {
			t.Fatal(err)
		}
	}
}

func walkedPaths(entries []WalkedEntry) map[string]bool {
	m := map[string]bool{}
	for _, e := range entries {
		m[e.Path] = true
	}
	return m
}

// ── WalkFiltered Tests ───────────────────────────────────────────────────

func TestWalkFiltered_IncludeGlob(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "a.log"), []byte("a"), 0644)
	os.WriteFile(filepath.Join(root, "b.txt"), []byte("b"), 0644)
	os.WriteFile(filepath.Join(root, "c.log"), []byte("c"), 0644)

	entries, err := WalkFiltered(root, FilterSpec{Include: []string{"*.log"}, Recursive: true})
	if err != nil {
		t.Fatalf("WalkFiltered: %v", err)
	}
	got := walkedPaths(entries)
	if !got[filepath.Join(root, "a.log")] || !got[filepath.Join(root, "c.log")] {
		t.Errorf("include *.log missed a.log/c.log: got %v", got)
	}
	if got[filepath.Join(root, "b.txt")] {
		t.Errorf("b.txt should not match *.log")
	}
	if len(entries) != 2 {
		t.Errorf("got %d entries, want 2: %v", len(entries), entries)
	}
}

func TestWalkFiltered_IncludeCaseInsensitive(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "VERSION"), []byte("v"), 0644)
	os.WriteFile(filepath.Join(root, "NOTVERSION"), []byte("n"), 0644)

	entries, err := WalkFiltered(root, FilterSpec{Include: []string{"version"}, Recursive: true})
	if err != nil {
		t.Fatalf("WalkFiltered: %v", err)
	}
	if len(entries) != 1 || entries[0].Path != filepath.Join(root, "VERSION") {
		t.Errorf("case-insensitive glob failed: got %v", entries)
	}
}

func TestWalkFiltered_ExcludePrunesDirAndFiles(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "keep.log"), []byte("k"), 0644)
	os.WriteFile(filepath.Join(root, "drop.tmp"), []byte("k"), 0644)
	os.MkdirAll(filepath.Join(root, "WinSxS", "x86"), 0755)
	os.WriteFile(filepath.Join(root, "WinSxS", "x86", "file.dll"), []byte("d"), 0644)
	os.MkdirAll(filepath.Join(root, "$Recycle.Bin", "S-1-5-18"), 0755)
	os.WriteFile(filepath.Join(root, "$Recycle.Bin", "S-1-5-18", "$I.dat"), []byte("r"), 0644)

	entries, err := WalkFiltered(root, FilterSpec{
		Include:   []string{"*"},
		Exclude:   []string{"*.tmp", "WinSxS", "$Recycle.Bin"},
		Recursive: true,
	})
	if err != nil {
		t.Fatalf("WalkFiltered: %v", err)
	}
	got := walkedPaths(entries)
	if !got[filepath.Join(root, "keep.log")] {
		t.Errorf("keep.log should be present: %v", got)
	}
	if got[filepath.Join(root, "drop.tmp")] {
		t.Errorf("drop.tmp should be excluded by *.tmp")
	}
	if got[filepath.Join(root, "WinSxS", "x86", "file.dll")] {
		t.Errorf("WinSxS subtree should be pruned")
	}
	if got[filepath.Join(root, "$Recycle.Bin", "S-1-5-18", "$I.dat")] {
		t.Errorf("$Recycle.Bin subtree should be pruned")
	}
}

func TestWalkFiltered_MaxSizeBoundary(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "exact.bin"), make([]byte, 1<<20), 0644)  // exactly 1 MiB
	os.WriteFile(filepath.Join(root, "over.bin"), make([]byte, 1<<20+1), 0644) // 1 MiB + 1

	entries, err := WalkFiltered(root, FilterSpec{Include: []string{"*.bin"}, MaxSizeMB: 1, Recursive: true})
	if err != nil {
		t.Fatalf("WalkFiltered: %v", err)
	}
	got := walkedPaths(entries)
	if !got[filepath.Join(root, "exact.bin")] {
		t.Errorf("exact.bin (== 1MiB) should be included at boundary")
	}
	if got[filepath.Join(root, "over.bin")] {
		t.Errorf("over.bin (> 1MiB) should be excluded")
	}
}

func TestWalkFiltered_MaxAgeBoundary(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	mkFile(t, filepath.Join(root, "recent.log"), 4, now.Add(-time.Hour))                  // within 5 days
	mkFile(t, filepath.Join(root, "in.log"), 4, now.AddDate(0, 0, -5).Add(time.Minute))   // just inside boundary
	mkFile(t, filepath.Join(root, "out.log"), 4, now.AddDate(0, 0, -5).Add(-time.Minute)) // just outside
	mkFile(t, filepath.Join(root, "old.log"), 4, now.AddDate(0, 0, -10))                  // 10 days old

	entries, err := WalkFiltered(root, FilterSpec{Include: []string{"*.log"}, MaxAgeDays: 5, Recursive: true})
	if err != nil {
		t.Fatalf("WalkFiltered: %v", err)
	}
	got := walkedPaths(entries)
	if !got[filepath.Join(root, "recent.log")] {
		t.Errorf("recent.log should be included")
	}
	if !got[filepath.Join(root, "in.log")] {
		t.Errorf("in.log (== boundary) should be included at boundary")
	}
	if got[filepath.Join(root, "out.log")] {
		t.Errorf("out.log (just older than boundary) should be excluded")
	}
	if got[filepath.Join(root, "old.log")] {
		t.Errorf("old.log (10 days old) should be excluded")
	}
}

func TestWalkFiltered_NonRecursive(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "top.txt"), []byte("t"), 0644)
	os.MkdirAll(filepath.Join(root, "sub"), 0755)
	os.WriteFile(filepath.Join(root, "sub", "nested.txt"), []byte("n"), 0644)

	entries, err := WalkFiltered(root, FilterSpec{Include: []string{"*"}}) // Recursive 缺省 false
	if err != nil {
		t.Fatalf("WalkFiltered: %v", err)
	}
	got := walkedPaths(entries)
	if !got[filepath.Join(root, "top.txt")] {
		t.Errorf("top.txt should be present: %v", got)
	}
	if got[filepath.Join(root, "sub", "nested.txt")] {
		t.Errorf("non-recursive walk should not descend into sub")
	}
}

func TestWalkFiltered_EmptyInclude_Error(t *testing.T) {
	root := t.TempDir()
	_, err := WalkFiltered(root, FilterSpec{Include: []string{}})
	if err == nil || !strings.Contains(err.Error(), "FILTER_EMPTY") {
		t.Fatalf("expected FILTER_EMPTY error, got %v", err)
	}
}

func TestWalkFiltered_SymlinkNotFollowed(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir() // 链接目标在 walk root 之外，只能经 symlink 到达
	os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("s"), 0644)
	link := filepath.Join(root, "link")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlink creation not permitted: %v", err)
	}

	entries, err := WalkFiltered(root, FilterSpec{Include: []string{"*"}, Recursive: true})
	if err != nil {
		t.Fatalf("WalkFiltered: %v", err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Path, "secret.txt") {
			t.Errorf("walk followed symlink into outside dir: %v", entries)
		}
	}
}

func TestWalkFiltered_EntryHasSizeAndModTime(t *testing.T) {
	root := t.TempDir()
	when := time.Now().Add(-2 * time.Hour)
	mkFile(t, filepath.Join(root, "data.log"), 100, when)

	entries, err := WalkFiltered(root, FilterSpec{Include: []string{"*.log"}, Recursive: true})
	if err != nil {
		t.Fatalf("WalkFiltered: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("got %d entries, want 1: %v", len(entries), entries)
	}
	if entries[0].Size != 100 {
		t.Errorf("Size = %d, want 100", entries[0].Size)
	}
	if !entries[0].ModTime.Equal(when) {
		t.Errorf("ModTime = %v, want %v", entries[0].ModTime, when)
	}
}
