package fs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFileTreePopulatesCorrectly(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "subdir"), 0755)
	os.WriteFile(filepath.Join(dir, "file1.txt"), []byte("hello"), 0644)
	os.WriteFile(filepath.Join(dir, "subdir", "file2.txt"), []byte("world"), 0644)

	root := NewNode(FolderMetadata{Path: dir})
	FileTree(root, TreeType{}, dir, 1)

	if len(root.Children) != 2 {
		t.Fatalf("expected 2 children (subdir + file1.txt), got %d", len(root.Children))
	}

	var hasDir, hasFile bool
	for _, child := range root.Children {
		switch meta := child.Metadata.(type) {
		case FolderMetadata:
			if meta.Path == "subdir" {
				hasDir = true
				if len(child.Children) != 1 {
					t.Errorf("subdir should have 1 child, got %d", len(child.Children))
				}
			}
		case FileMetadata:
			if meta.Path == "file1.txt" {
				hasFile = true
			}
		}
	}
	if !hasDir {
		t.Error("expected subdir in tree")
	}
	if !hasFile {
		t.Error("expected file1.txt in tree")
	}
}

func TestFileTreeDirOnly(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "subdir"), 0755)
	os.WriteFile(filepath.Join(dir, "file.txt"), []byte("data"), 0644)

	root := NewNode(FolderMetadata{Path: dir})
	FileTree(root, TreeType{Dir: true}, dir, 1)

	if len(root.Children) != 1 {
		t.Fatalf("expected 1 child (subdir only), got %d", len(root.Children))
	}
	if _, ok := root.Children[0].Metadata.(FolderMetadata); !ok {
		t.Error("expected child to be a folder")
	}
}

func TestTreeReturnsNode(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b"), 0644)

	n := Tree(dir, TreeType{})
	if len(n.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(n.Children))
	}
}
