package fileinfo

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGet_KnownFile(t *testing.T) {
	path := filepath.Join(os.Getenv("SystemRoot"), "System32", "kernel32.dll")

	info, _, err := Get(path, Options{})
	if err != nil {
		t.Fatalf("Get(%q) failed: %v", path, err)
	}
	if !info.ImageExists {
		t.Error("ImageExists = false, want true")
	}
	if info.Size <= 0 {
		t.Errorf("Size = %d, want > 0", info.Size)
	}
	if info.SizeKB <= 0 {
		t.Errorf("SizeKB = %f, want > 0", info.SizeKB)
	}
	if info.Version == "" {
		t.Error("Version is empty")
	}
	if info.Company == "" {
		t.Error("Company is empty")
	}
	t.Logf("FileInfo: Path=%q Size=%d SizeKB=%.2f Version=%q Company=%q Desc=%q",
		info.Path, info.Size, info.SizeKB, info.Version, info.Company, info.Description)
}

func TestGet_SHA1Field(t *testing.T) {
	selfPath, err := os.Executable()
	if err != nil {
		t.Fatalf("failed to get executable path: %v", err)
	}
	info, _, err := Get(selfPath, Options{SHA1: true})
	if err != nil {
		t.Fatalf("Get(%q) failed: %v", selfPath, err)
	}
	if info.SHA1 == "" {
		t.Error("SHA1 is empty, expected a 40-char hex string")
	}
	if len(info.SHA1) != 40 {
		t.Errorf("SHA1 length = %d, want 40", len(info.SHA1))
	}
	t.Logf("SHA1 = %s", info.SHA1)
}

func TestGet_FileTimes(t *testing.T) {
	selfPath, err := os.Executable()
	if err != nil {
		t.Fatalf("failed to get executable path: %v", err)
	}
	info, _, err := Get(selfPath, Options{})
	if err != nil {
		t.Fatalf("Get(%q) failed: %v", selfPath, err)
	}
	if info.FileTimes.Create <= 0 {
		t.Errorf("FileTimes.Create = %d, want > 0", info.FileTimes.Create)
	}
	if info.FileTimes.Modify <= 0 {
		t.Errorf("FileTimes.Modify = %d, want > 0", info.FileTimes.Modify)
	}
	if info.FileTimes.Access <= 0 {
		t.Errorf("FileTimes.Access = %d, want > 0", info.FileTimes.Access)
	}
	t.Logf("FileTimes: Create=%d Modify=%d Access=%d",
		info.FileTimes.Create, info.FileTimes.Modify, info.FileTimes.Access)
}

func TestGet_Signature(t *testing.T) {
	path := filepath.Join(os.Getenv("SystemRoot"), "System32", "kernel32.dll")
	info, _, err := Get(path, Options{Signature: true})
	if err != nil {
		t.Fatalf("Get(%q) failed: %v", path, err)
	}
	if len(info.Signature.Signatures) == 0 {
		t.Error("Signature.Signatures is empty, expected at least one signer for kernel32.dll")
	}
	// First signer should have basic fields
	s := info.Signature.Signatures[0]
	if s.Signer == "" {
		t.Error("first signer Signer is empty")
	}
	if s.DigestAlgo == "" {
		t.Error("first signer DigestAlgo is empty")
	}
	t.Logf("Signature: %d signers, first: Signer=%q DigestAlgo=%q IsValid=%v",
		len(info.Signature.Signatures), s.Signer, s.DigestAlgo, s.IsValid)
}

func TestGet_UnsignedFile(t *testing.T) {
	dir := t.TempDir()
	unsignedFile := filepath.Join(dir, "unsigned.txt")
	if err := os.WriteFile(unsignedFile, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	info, _, err := Get(unsignedFile, Options{Signature: true})
	if err != nil {
		t.Fatalf("Get(%q) failed: %v", unsignedFile, err)
	}
	if len(info.Signature.Signatures) != 0 {
		t.Errorf("Signature.Signatures = %d items, want 0", len(info.Signature.Signatures))
	}
}

func TestGet_NonExistent(t *testing.T) {
	info, _, err := Get(filepath.Join(t.TempDir(), "nonexistent.exe"), Options{})
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
	if info.ImageExists {
		t.Error("ImageExists = true, want false for non-existent file")
	}
}

func TestGet_Publisher(t *testing.T) {
	// For a signed file like kernel32.dll, Publisher should be the signer CN
	path := filepath.Join(os.Getenv("SystemRoot"), "System32", "kernel32.dll")
	info, _, err := Get(path, Options{SHA1: true, Signature: true})
	if err != nil {
		t.Fatalf("Get(%q) failed: %v", path, err)
	}
	if info.Publisher == "" {
		t.Error("Publisher is empty for signed kernel32.dll")
	}
	t.Logf("Publisher = %q", info.Publisher)
}

func TestGet_SelfBinary(t *testing.T) {
	selfPath, err := os.Executable()
	if err != nil {
		t.Fatalf("failed to get executable path: %v", err)
	}
	info, _, err := Get(selfPath, Options{})
	if err != nil {
		t.Fatalf("Get(%q) failed: %v", selfPath, err)
	}
	if info.Path == "" {
		t.Error("Path is empty")
	}
	if info.Size <= 0 {
		t.Errorf("Size = %d, want > 0", info.Size)
	}
	if info.SizeKB <= 0 {
		t.Errorf("SizeKB = %f, want > 0", info.SizeKB)
	}
}

func TestGet_Directory(t *testing.T) {
	info, _, err := Get(t.TempDir(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !info.ImageExists {
		t.Error("ImageExists = false for a directory")
	}
}

// TestGet_NoCache_DeletedFileFails 锁「Get 无缓存、无状态」契约：
// 第一次 Get 成功后删除文件，第二次 Get 必须报错（旧全局缓存实现会返回陈旧缓存）。
func TestGet_NoCache_DeletedFileFails(t *testing.T) {
	dir := t.TempDir()
	testFile := filepath.Join(dir, "gone.exe")
	if err := os.WriteFile(testFile, []byte("MZ-test-bytes"), 0644); err != nil {
		t.Fatal(err)
	}

	// 第一次 Get：裸组装完整字段（含 SHA1）
	if _, _, err := Get(testFile, Options{SHA1: true, Signature: true}); err != nil {
		t.Fatalf("first Get(%q) failed: %v", testFile, err)
	}

	// 删除文件——无缓存契约：二次 Get 必须报错
	if err := os.Remove(testFile); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Get(testFile, Options{SHA1: true, Signature: true}); err == nil {
		t.Fatal("second Get after file deletion must error (no-cache contract), got nil")
	}
}

// TestGet_AssembleFields 锁无缓存裸组装后 FileInfo 字段集完整
// （exists/size/version/company/sha1 40hex/file_times/signature 全齐）。
func TestGet_AssembleFields(t *testing.T) {
	path := filepath.Join(os.Getenv("SystemRoot"), "System32", "kernel32.dll")

	info, sha1Short, err := Get(path, Options{SHA1: true, Signature: true})
	if err != nil {
		t.Fatalf("Get(%q) failed: %v", path, err)
	}
	if !info.ImageExists {
		t.Error("ImageExists = false, want true")
	}
	if info.Size <= 0 {
		t.Errorf("Size = %d, want > 0", info.Size)
	}
	if info.SizeKB <= 0 {
		t.Errorf("SizeKB = %f, want > 0", info.SizeKB)
	}
	if info.Version == "" {
		t.Error("Version is empty")
	}
	if info.Company == "" {
		t.Error("Company is empty")
	}
	if len(info.SHA1) != 40 {
		t.Errorf("SHA1 length = %d, want 40 (hex)", len(info.SHA1))
	}
	if sha1Short == "" || len(sha1Short) != 12 {
		t.Errorf("sha1Short = %q, want 12-char", sha1Short)
	}
	if info.FileTimes.Create <= 0 || info.FileTimes.Modify <= 0 || info.FileTimes.Access <= 0 {
		t.Errorf("FileTimes incomplete: %+v", info.FileTimes)
	}
	if len(info.Signature.Signatures) == 0 {
		t.Error("Signature.Signatures is empty, want at least one signer for kernel32.dll")
	}
	t.Logf("FileInfo: path=%q size=%d version=%q company=%q sha1=%s times=%+v",
		info.Path, info.Size, info.Version, info.Company, info.SHA1, info.FileTimes)
}
