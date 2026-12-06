package engine

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

func TestDiskProvider_ReadsSource(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "lib")
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatal(err)
	}
	src := `x = 42`
	if err := os.WriteFile(filepath.Join(sub, "reg.star"), []byte(src), 0644); err != nil {
		t.Fatal(err)
	}

	p := NewDiskProvider(root)
	data, isBytecode, err := p.Read("lib/reg.star")
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}
	if isBytecode {
		t.Error("expected source, got bytecode")
	}
	if string(data) != src {
		t.Errorf("data = %q, want %q", data, src)
	}
}

func TestDiskProvider_PrefersStarc(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "lib")
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "reg.starc"), []byte("!sky-bytes"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "reg.star"), []byte("source"), 0644); err != nil {
		t.Fatal(err)
	}

	p := NewDiskProvider(root)
	data, isBytecode, err := p.Read("lib/reg.star")
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}
	if !isBytecode {
		t.Error("expected bytecode (.starc preferred), got source")
	}
	if string(data) != "!sky-bytes" {
		t.Errorf("data = %q, want %q", data, "!sky-bytes")
	}
}

func TestDiskProvider_NotFound(t *testing.T) {
	p := NewDiskProvider(t.TempDir())
	if _, _, err := p.Read("lib/missing.star"); err == nil || !os.IsNotExist(err) {
		t.Fatalf("expected os.ErrNotExist, got %v", err)
	}
}

func TestBundleProvider_ReadsKey(t *testing.T) {
	b64 := base64.StdEncoding.EncodeToString([]byte("!sky-starc"))
	files := map[string]string{"@std//lib/reg.star": b64}
	p := NewBundleProvider("@std", files)

	data, isBytecode, err := p.Read("lib/reg.star")
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}
	if !isBytecode {
		t.Error("expected bytecode, got source")
	}
	if string(data) != "!sky-starc" {
		t.Errorf("data = %q, want %q", data, "!sky-starc")
	}
}

func TestBundleProvider_NotFound(t *testing.T) {
	p := NewBundleProvider("@std", map[string]string{})
	if _, _, err := p.Read("lib/missing.star"); err == nil || !os.IsNotExist(err) {
		t.Fatalf("expected os.ErrNotExist, got %v", err)
	}
}

func TestBundleProvider_CorruptBase64(t *testing.T) {
	p := NewBundleProvider("", map[string]string{"//main.star": "!!!not-base64!!!"})
	if _, _, err := p.Read("main.star"); err == nil {
		t.Fatal("expected error for corrupt base64, got nil")
	}
}
