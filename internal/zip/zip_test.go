package zip

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompressFolder(t *testing.T) {
	srcDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(srcDir, "subdir"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "file1.txt"), []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "subdir", "file2.txt"), []byte("world"), 0644); err != nil {
		t.Fatal(err)
	}

	destZip := filepath.Join(t.TempDir(), "test.zip")

	err := CompressFolder(Compress{
		SrcDir:  srcDir,
		DestZip: destZip,
	})
	if err != nil {
		t.Fatalf("CompressFolder failed: %v", err)
	}

	if _, err := os.Stat(destZip); os.IsNotExist(err) {
		t.Fatal("zip file was not created")
	}

	reader, err := zip.OpenReader(destZip)
	if err != nil {
		t.Fatalf("failed to open zip: %v", err)
	}
	defer reader.Close()

	if len(reader.File) != 4 {
		t.Fatalf("expected 4 entries, got %d", len(reader.File))
	}

	names := make(map[string]bool)
	for _, f := range reader.File {
		names[strings.ReplaceAll(f.Name, "\\", "/")] = true
	}
	if !names["./"] {
		t.Error("./ not found in archive")
	}
	if !names["file1.txt"] {
		t.Error("file1.txt not found in archive")
	}
	if !names["subdir/file2.txt"] {
		t.Error("subdir/file2.txt not found in archive")
	}
	if !names["subdir/"] {
		t.Error("subdir/ not found in archive")
	}
}

func TestCompressFolder_SourceNotExists(t *testing.T) {
	err := CompressFolder(Compress{
		SrcDir:  filepath.Join(t.TempDir(), "nonexistent"),
		DestZip: filepath.Join(t.TempDir(), "out.zip"),
	})
	if err == nil {
		t.Fatal("expected error for nonexistent source")
	}
}

func TestCompressFolder_EmptyDir(t *testing.T) {
	srcDir := t.TempDir()
	destZip := filepath.Join(t.TempDir(), "empty.zip")

	err := CompressFolder(Compress{
		SrcDir:  srcDir,
		DestZip: destZip,
	})
	if err != nil {
		t.Fatalf("CompressFolder failed: %v", err)
	}

	reader, err := zip.OpenReader(destZip)
	if err != nil {
		t.Fatalf("failed to open zip: %v", err)
	}
	defer reader.Close()

	if len(reader.File) != 1 {
		t.Fatalf("expected 1 entry for empty dir, got %d", len(reader.File))
	}
}
