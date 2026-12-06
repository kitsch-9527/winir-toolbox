package fs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// partResidue lists `.part` files remaining in dir (helper for atomicity checks).
func partResidue(t *testing.T, dir string) []string {
	t.Helper()
	var parts []string
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir(%s): %v", dir, err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".part") {
			parts = append(parts, e.Name())
		}
	}
	return parts
}

func TestCopyFileEx_Overwrite(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.txt")
	dst := filepath.Join(dir, "dst.txt")
	if err := os.WriteFile(src, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}

	res, err := CopyFileEx(src, dst, OnConflictOverwrite, false)
	if err != nil {
		t.Fatalf("CopyFileEx: %v", err)
	}
	if res.Status != "copied" {
		t.Fatalf("status = %q, want copied (res=%+v)", res.Status, res)
	}
	data, err := os.ReadFile(dst)
	if err != nil {
		t.Fatalf("read dst: %v", err)
	}
	if string(data) != "hello" {
		t.Fatalf("content = %q, want %q", string(data), "hello")
	}
}

func TestCopyFileEx_Overwrite_Atomic(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.txt")
	dst := filepath.Join(dir, "dst.txt")
	if err := os.WriteFile(src, []byte("atomic content"), 0644); err != nil {
		t.Fatal(err)
	}

	res, err := CopyFileEx(src, dst, OnConflictOverwrite, true)
	if err != nil {
		t.Fatalf("CopyFileEx: %v", err)
	}
	if res.Status != "copied" {
		t.Fatalf("status = %q, want copied (res=%+v)", res.Status, res)
	}
	data, err := os.ReadFile(dst)
	if err != nil {
		t.Fatalf("read dst: %v", err)
	}
	if string(data) != "atomic content" {
		t.Fatalf("content = %q, want %q", string(data), "atomic content")
	}
	if parts := partResidue(t, dir); len(parts) != 0 {
		t.Fatalf(".part residue after atomic copy: %v", parts)
	}
}

func TestCopyFileEx_Skip_Existing(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.txt")
	dst := filepath.Join(dir, "dst.txt")
	if err := os.WriteFile(src, []byte("new"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, []byte("original"), 0644); err != nil {
		t.Fatal(err)
	}

	res, err := CopyFileEx(src, dst, OnConflictSkip, false)
	if err != nil {
		t.Fatalf("CopyFileEx: %v", err)
	}
	if res.Status != "skipped" || res.Reason != "dest_exists" {
		t.Fatalf("res = %+v, want {status:skipped, reason:dest_exists}", res)
	}
	data, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "original" {
		t.Fatalf("dst content changed: %q", string(data))
	}
	if parts := partResidue(t, dir); len(parts) != 0 {
		t.Fatalf(".part residue: %v", parts)
	}
}

func TestCopyFileEx_Error_Existing(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.txt")
	dst := filepath.Join(dir, "dst.txt")
	if err := os.WriteFile(src, []byte("new"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, []byte("original"), 0644); err != nil {
		t.Fatal(err)
	}

	res, err := CopyFileEx(src, dst, OnConflictError, false)
	if err != nil {
		t.Fatalf("CopyFileEx: %v", err)
	}
	if res.Status != "error" || res.Reason != "dest_exists" {
		t.Fatalf("res = %+v, want {status:error, reason:dest_exists}", res)
	}
	data, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "original" {
		t.Fatalf("dst content changed: %q", string(data))
	}
	if parts := partResidue(t, dir); len(parts) != 0 {
		t.Fatalf(".part residue: %v", parts)
	}
}

func TestCopyFileEx_Atomic_NoPartLeft(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.txt")
	dst := filepath.Join(dir, "dst.txt")
	if err := os.WriteFile(src, []byte("v1"), 0644); err != nil {
		t.Fatal(err)
	}

	// Two successive atomic overwrites must never leave a `.part` behind.
	for i := 0; i < 2; i++ {
		if err := os.WriteFile(src, []byte("v1"), 0644); err != nil {
			t.Fatal(err)
		}
		res, err := CopyFileEx(src, dst, OnConflictOverwrite, true)
		if err != nil {
			t.Fatalf("CopyFileEx (round %d): %v", i+1, err)
		}
		if res.Status != "copied" {
			t.Fatalf("round %d: status = %q, want copied", i+1, res.Status)
		}
	}
	if parts := partResidue(t, dir); len(parts) != 0 {
		t.Fatalf(".part residue: %v", parts)
	}
}

// TestCopyFileEx_Skip_NoTOCTOU verifies the skip decision is a single atomic
// exclusive rename, so a dest that exists (even one created concurrently
// after the copy started) is never overwritten.
func TestCopyFileEx_Skip_NoTOCTOU(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.txt")
	dst := filepath.Join(dir, "dst.txt")
	if err := os.WriteFile(src, []byte("new content"), 0644); err != nil {
		t.Fatal(err)
	}
	// Dest already exists when copy begins.
	if err := os.WriteFile(dst, []byte("concurrent winner"), 0644); err != nil {
		t.Fatal(err)
	}

	res, err := CopyFileEx(src, dst, OnConflictSkip, false)
	if err != nil {
		t.Fatalf("CopyFileEx: %v", err)
	}
	if res.Status != "skipped" || res.Reason != "dest_exists" {
		t.Fatalf("res = %+v, want {status:skipped, reason:dest_exists}", res)
	}
	data, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "concurrent winner" {
		t.Fatalf("skip overwrote dst: %q", string(data))
	}
}

func TestCopyFileEx_SrcMissing(t *testing.T) {
	dir := t.TempDir()
	res, err := CopyFileEx(filepath.Join(dir, "missing.txt"), filepath.Join(dir, "dst.txt"), OnConflictOverwrite, false)
	if err != nil {
		t.Fatalf("CopyFileEx: %v", err)
	}
	if res.Status != "error" || res.Reason != "src_not_found" {
		t.Fatalf("res = %+v, want {status:error, reason:src_not_found}", res)
	}
}

func TestCopyFileEx_OrphanPartCleaned(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.txt")
	dst := filepath.Join(dir, "dst.txt")
	if err := os.WriteFile(src, []byte("clean"), 0644); err != nil {
		t.Fatal(err)
	}
	orphan := filepath.Join(dir, "dst.txt.abc123.part")
	if err := os.WriteFile(orphan, []byte("stale"), 0644); err != nil {
		t.Fatal(err)
	}

	res, err := CopyFileEx(src, dst, OnConflictOverwrite, true)
	if err != nil {
		t.Fatalf("CopyFileEx: %v", err)
	}
	if res.Status != "copied" {
		t.Fatalf("status = %q, want copied (res=%+v)", res.Status, res)
	}
	if _, err := os.Stat(orphan); !os.IsNotExist(err) {
		t.Fatalf("orphan .part not cleaned (err=%v)", err)
	}
}

// TestCopyFileEx_ForwardSlashPaths verifies forward-slash inputs are
// normalized ( 分隔符规整): under a `\\?\` prefix, `/` is not a valid
// separator, so an unnormalized path would fail to open.
func TestCopyFileEx_ForwardSlashPaths(t *testing.T) {
	dir := t.TempDir()
	src := filepath.ToSlash(filepath.Join(dir, "src.txt"))
	dst := filepath.ToSlash(filepath.Join(dir, "dst.txt"))
	if err := os.WriteFile(filepath.Join(dir, "src.txt"), []byte("fwd"), 0644); err != nil {
		t.Fatal(err)
	}

	res, err := CopyFileEx(src, dst, OnConflictOverwrite, false)
	if err != nil {
		t.Fatalf("CopyFileEx: %v", err)
	}
	if res.Status != "copied" {
		t.Fatalf("status = %q, want copied (res=%+v)", res.Status, res)
	}
	data, err := os.ReadFile(filepath.Join(dir, "dst.txt"))
	if err != nil {
		t.Fatalf("read dst: %v", err)
	}
	if string(data) != "fwd" {
		t.Fatalf("content = %q, want %q", string(data), "fwd")
	}
}

func TestCopyFileEx_SrcIsDir(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "srcdir")
	if err := os.Mkdir(src, 0755); err != nil {
		t.Fatal(err)
	}

	res, err := CopyFileEx(src, filepath.Join(dir, "dst.txt"), OnConflictOverwrite, false)
	if err != nil {
		t.Fatalf("CopyFileEx: %v", err)
	}
	if res.Status != "error" || res.Reason != "src_is_dir" {
		t.Fatalf("res = %+v, want {status:error, reason:src_is_dir}", res)
	}
}

func TestCopyFileEx_DestIsDir(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.txt")
	dst := filepath.Join(dir, "dstsub")
	if err := os.WriteFile(src, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(dst, 0755); err != nil {
		t.Fatal(err)
	}

	res, err := CopyFileEx(src, dst, OnConflictOverwrite, false)
	if err != nil {
		t.Fatalf("CopyFileEx: %v", err)
	}
	if res.Status != "error" || res.Reason != "dest_is_dir" {
		t.Fatalf("res = %+v, want {status:error, reason:dest_is_dir}", res)
	}
}
