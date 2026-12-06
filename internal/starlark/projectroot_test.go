package starlark

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindProjectRoot_FindsMarkerInAncestor(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ProjectRootMarker), []byte(""), 0644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatal(err)
	}
	if got := FindProjectRoot(sub); got != root {
		t.Errorf("FindProjectRoot(%q) = %q, want %q", sub, got, root)
	}
}

func TestFindProjectRoot_MarkerInSameDir(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ProjectRootMarker), []byte(""), 0644); err != nil {
		t.Fatal(err)
	}
	if got := FindProjectRoot(root); got != root {
		t.Errorf("FindProjectRoot(%q) = %q, want %q", root, got, root)
	}
}

func TestFindProjectRoot_FallsBackToStartDir(t *testing.T) {
	dir := t.TempDir()
	// 显式验证：从 temp 目录上溯到驱动器根，沿途均无 .collectroot 标记
	// （不依赖 t.TempDir() 祖先是否共享标记目录，保证退回语义成立）。
	for d := dir; ; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, ProjectRootMarker)); err == nil {
			t.Fatalf("unexpected %s marker at %q (breaks fallback precondition)", ProjectRootMarker, d)
		}
		parent := filepath.Dir(d)
		if parent == d {
			break // 到驱动器根
		}
	}
	if got := FindProjectRoot(dir); got != dir {
		t.Errorf("FindProjectRoot(%q) = %q, want %q (fallback to start dir)", dir, got, dir)
	}
}
