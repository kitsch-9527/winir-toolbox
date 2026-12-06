package file

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestFileHash_MissingPath(t *testing.T) {
	_, err := FileHash(thread(), nil, starlark.Tuple{}, nil)
	if err == nil {
		t.Fatal("expected error for missing path")
	}
	if err != nil && !strings.Contains(err.Error(), "file_hash") {
		t.Errorf("error %q missing 'file_hash' prefix", err)
	}
}

// ── 行为（临时文件）────────────────────────────────────────────────────────

func TestFileHash_SHA1Default(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "test.txt")
	content := "hello world"
	os.WriteFile(filePath, []byte(content), 0644)

	v, err := FileHash(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("path"), starlark.String(filePath)},
	})
	if err != nil {
		t.Fatalf("FileHash: %v", err)
	}
	if got, _ := starlark.AsString(v); got != sha1Hex(content) {
		t.Errorf("hash = %q, want %q (default algo sha1)", got, sha1Hex(content))
	}
}

func TestFileHash_MD5(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "test.txt")
	content := "hello world"
	os.WriteFile(filePath, []byte(content), 0644)

	v, err := FileHash(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("path"), starlark.String(filePath)},
		{starlark.String("algo"), starlark.String("md5")},
	})
	if err != nil {
		t.Fatalf("FileHash: %v", err)
	}
	if got, _ := starlark.AsString(v); got != md5Hex(content) {
		t.Errorf("hash = %q, want %q", got, md5Hex(content))
	}
}

func TestFileHash_SHA256(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "test.txt")
	content := "hello world"
	os.WriteFile(filePath, []byte(content), 0644)

	v, err := FileHash(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("path"), starlark.String(filePath)},
		{starlark.String("algo"), starlark.String("sha256")},
	})
	if err != nil {
		t.Fatalf("FileHash: %v", err)
	}
	if got, _ := starlark.AsString(v); got != sha256Hex(content) {
		t.Errorf("hash = %q, want %q", got, sha256Hex(content))
	}
}

func TestFileHash_UnsupportedAlgo(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "test.txt")
	os.WriteFile(filePath, []byte("data"), 0644)

	_, err := FileHash(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("path"), starlark.String(filePath)},
		{starlark.String("algo"), starlark.String("crc32")},
	})
	if err == nil {
		t.Fatal("expected error for unsupported algo")
	}
}

func TestFileHash_FileNotFound(t *testing.T) {
	_, err := FileHash(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("path"), starlark.String("C:\\nonexistent_file_12345.txt")},
	})
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
}

func sha1Hex(s string) string {
	h := sha1.Sum([]byte(s))
	return hex.EncodeToString(h[:])
}

func md5Hex(s string) string {
	h := md5.Sum([]byte(s))
	return hex.EncodeToString(h[:])
}

func sha256Hex(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}
