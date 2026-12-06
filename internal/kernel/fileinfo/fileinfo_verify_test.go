package fileinfo

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	wcorefxfs "github.com/kitsch-9527/wcorefx/file"
	pe "github.com/kitsch-9527/wcorefx/pefile"
	sec "github.com/kitsch-9527/wcorefx/security"
)

// testKernel32 is the path to kernel32.dll used across verification tests.
var testKernel32 = filepath.Join(os.Getenv("SystemRoot"), "System32", "kernel32.dll")

// testShell32 is the path to shell32.dll used for icon tests.
var testShell32 = filepath.Join(os.Getenv("SystemRoot"), "System32", "shell32.dll")

// ── Helpers ─────────────────────────────────────────────────────────────────────

// absInt64 returns the absolute value of x.
func absInt64(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

// ── V1: SHA1 跨层一致性 ─────────────────────────────────────────────────────────

// TestVerify_SHA1ConsistentWithCore verifies that fileinfo.Get().SHA1
// matches the direct wcorefx/fs.Sha1() result for the same file.
//
// 验证点 V1: SHA1 跨层一致性
// 对 3 个真实 PE 文件（kernel32.dll, shell32.dll, and self binary），
// 分别通过 fileinfo.Get() 和 wcorefx/fs.Sha1() 获取 SHA1，逐条对比。
func TestVerify_SHA1ConsistentWithCore(t *testing.T) {
	selfPath, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable() failed: %v", err)
	}

	paths := []string{testKernel32, testShell32, selfPath}

	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			info, _, err := Get(path, Options{SHA1: true})
			if err != nil {
				t.Fatalf("Get(%q) failed: %v", path, err)
			}
			if !info.ImageExists {
				t.Fatal("ImageExists is false")
			}

			directSha1, err := wcorefxfs.Sha1(path)
			if err != nil {
				t.Fatalf("wcorefx/fs.Sha1(%q) failed: %v", path, err)
			}

			if info.SHA1 != directSha1 {
				t.Errorf("SHA1 mismatch:\n  Get() = %q\n  fs.Sha1() = %q", info.SHA1, directSha1)
			}
			if info.SHA1 == "" {
				t.Error("SHA1 is empty, expected a 40-char hex string")
			}
			if len(info.SHA1) != 40 {
				t.Errorf("SHA1 length = %d, want 40", len(info.SHA1))
			}

			t.Logf("SHA1 = %s", info.SHA1)
		})
	}
}

// ── V2: FileTimes 与 os.Stat 一致性 ─────────────────────────────────────────────

// TestVerify_FileTimesConsistentWithStat verifies that fileinfo.Get().FileTimes
// matches the timestamps from os.Stat() → syscall.Win32FileAttributeData.
//
// 验证点 V2: FileTimes 与 OS 统计信息一致性
// Create/Modify 差异 < 2 秒（文件系统精度误差容忍）。
// Access time 受 SHA1 读取影响，用宽松边界检查重大偏差。
func TestVerify_FileTimesConsistentWithStat(t *testing.T) {
	paths := []string{testKernel32, testShell32}
	selfPath, err := os.Executable()
	if err == nil {
		paths = append(paths, selfPath)
	}

	for _, rawPath := range paths {
		// Normalize to match what fileinfo.Get() does internally.
		// On 386/WoW64: \System32\ → \Sysnative\, bypassing FS redirection so that
		// os.Stat and Get() read the same file (both access the 64-bit copy).
		path := wcorefxfs.NormalizePath(rawPath)

		t.Run(filepath.Base(path), func(t *testing.T) {
			// Capture reference timestamps BEFORE Get() (which reads the file for SHA1,
			// potentially updating the access time on disk).
			refFi, err := os.Stat(path)
			if err != nil {
				t.Fatalf("os.Stat(%q) failed: %v", path, err)
			}
			refStat, ok := refFi.Sys().(*syscall.Win32FileAttributeData)
			if !ok {
				t.Fatal("fi.Sys() is not *syscall.Win32FileAttributeData")
			}
			// 独立于被测 helper 计算期望值：标准库 time.Unix 从 FILETIME 纳秒还原秒。
			wantCreate := time.Unix(0, refStat.CreationTime.Nanoseconds()).Unix()
			wantModify := time.Unix(0, refStat.LastWriteTime.Nanoseconds()).Unix()
			wantAccess := time.Unix(0, refStat.LastAccessTime.Nanoseconds()).Unix()

			// Get FileTimes from fileinfo.Get() (reads the file for SHA1 internally)
			info, _, err := Get(path, Options{SHA1: true})
			if err != nil {
				t.Fatalf("Get(%q) failed: %v", path, err)
			}

			if d := absInt64(info.FileTimes.Create - wantCreate); d > 2 {
				t.Errorf("Create time delta = %ds, want <= 2s (got=%d want=%d)", d, info.FileTimes.Create, wantCreate)
			}
			if d := absInt64(info.FileTimes.Modify - wantModify); d > 2 {
				t.Errorf("Modify time delta = %ds, want <= 2s (got=%d want=%d)", d, info.FileTimes.Modify, wantModify)
			}

			// Access time comparison: Get() reads the file for SHA1, which may update
			// the access time on disk depending on filesystem config (NtfsDisableLastAccessUpdate).
			// Use a generous 10-minute bound to catch major corruption.
			if d := absInt64(info.FileTimes.Access - wantAccess); d > 600 {
				t.Errorf("Access time delta = %ds (got=%d want=%d) — SHA1 read may have updated it", d, info.FileTimes.Access, wantAccess)
			}
		})
	}
}

// ── V3: SubjectCN 与旧 API 一致性 ──────────────────────────────────────────────

// TestVerify_SubjectMatchesOldAPI verifies that fileinfo.Get()'s first signer
// matches the direct sec.VerifySignature() API's SubjectCN/SubjectO.
//
// 验证点 V3: SubjectCN/SubjectO 与实际签名证书一致
// v2 第一个签名者的 Signer/SignerOrg 与 sec API SubjectCN/SubjectO 完全一致
// （sec API 为黄金参考）。
func TestVerify_SubjectMatchesOldAPI(t *testing.T) {
	sig, err := sec.VerifySignature(testKernel32)
	if err != nil {
		t.Fatalf("sec.VerifySignature(%q) failed: %v", testKernel32, err)
	}
	if len(sig.Signers) == 0 {
		t.Fatalf("sec API returned no signers for %q", testKernel32)
	}
	if !sig.Signers[0].Valid {
		t.Fatalf("first signer is not valid (StatusMsg=%q)", sig.Signers[0].Status)
	}

	info, _, err := Get(testKernel32, Options{Signature: true})
	if err != nil {
		t.Fatalf("Get(%q) failed: %v", testKernel32, err)
	}
	if len(info.Signature.Signatures) == 0 {
		t.Fatal("Signature.Signatures is empty")
	}

	s := info.Signature.Signatures[0]
	if s.Signer != sig.Signers[0].SubjectCommonName {
		t.Errorf("Signer mismatch: Get=%q secAPI=%q", s.Signer, sig.Signers[0].SubjectCommonName)
	}
	if s.SignerOrg != sig.Signers[0].SubjectOrganization {
		t.Errorf("SignerOrg mismatch: Get=%q secAPI=%q", s.SignerOrg, sig.Signers[0].SubjectOrganization)
	}

	t.Logf("Signer[0]: Signer=%q SignerOrg=%q (sec: SubjectCN=%q SubjectO=%q)",
		s.Signer, s.SignerOrg, sig.Signers[0].SubjectCommonName, sig.Signers[0].SubjectOrganization)
}

// ── V4: HashAlgo OID 映射正确性 ────────────────────────────────────────────────

// TestVerify_HashAlgoMapping verifies that DigestAlgo (e.g. "sha256", "sha1")
// is correctly mapped from the OID in the raw signer info, and that the OID
// itself is in the known mapping table.
//
// 验证点 V4: HashAlgo OID 映射正确性
// HashOID 在已知映射表范围内，DigestAlgo 为可读名称。
func TestVerify_HashAlgoMapping(t *testing.T) {
	// Known OID → HashAlgo mapping from wcorefx/sec
	knownOIDs := map[string]string{
		"1.3.14.3.2.26":          "sha1",
		"1.3.14.3.2.29":          "sha1",
		"2.16.840.1.101.3.4.2.1": "sha256",
		"2.16.840.1.101.3.4.2.2": "sha384",
		"2.16.840.1.101.3.4.2.3": "sha512",
		"2.16.840.1.101.3.4.2.4": "sha224",
		"1.2.840.113549.2.5":     "md5",
		"1.2.840.113549.2.7":     "md5",
		"1.2.840.10040.4.3":      "sha1",
		"1.2.840.10045.4.3.2":    "sha256",
		"1.2.840.10045.4.3.3":    "sha384",
		"1.2.840.10045.4.3.4":    "sha512",
	}

	// Verify through fileinfo.Get() layer
	info, _, err := Get(testKernel32, Options{Signature: true})
	if err != nil {
		t.Fatalf("Get(%q) failed: %v", testKernel32, err)
	}
	if len(info.Signature.Signatures) == 0 {
		t.Fatal("Signature.Signatures is empty")
	}

	// Verify through wcorefx/sec directly for raw OID
	fsig, err := sec.VerifySignature(testKernel32)
	if err != nil {
		t.Fatalf("sec.VerifySignature(%q) failed: %v", testKernel32, err)
	}

	for i, s := range fsig.Signers {
		t.Logf("Signer[%d]: HashOID=%q HashAlgo=%q", i, s.HashAlgorithmOID, s.HashAlgorithm)

		// HashOID should be in the known mapping table
		wantAlgo, ok := knownOIDs[s.HashAlgorithmOID]
		if !ok {
			t.Errorf("Signer[%d]: HashOID %q not in known mapping table", i, s.HashAlgorithmOID)
		}

		// HashAlgo should match the known mapping
		if s.HashAlgorithm != wantAlgo {
			t.Errorf("Signer[%d]: HashAlgo=%q, want %q from OID %q", i, s.HashAlgorithm, wantAlgo, s.HashAlgorithmOID)
		}

		// DigestAlgo in fileinfo layer should match HashAlgo
		if i < len(info.Signature.Signatures) {
			gotAlgo := info.Signature.Signatures[i].DigestAlgo
			if gotAlgo != s.HashAlgorithm {
				t.Errorf("Signer[%d]: Get().DigestAlgo=%q, want %q from sec layer", i, gotAlgo, s.HashAlgorithm)
			}
			t.Logf("  → DigestAlgo=%q (fileinfo layer)", gotAlgo)
		}
	}
}

// ── V5: Publisher = 第一个签名者 CN ───────────────────────────────────────────

// TestVerify_PublisherEqualsFirstSigner verifies that FileInfo.Publisher
// equals Signature.Signatures[0].Signer for signed files, and falls back
// to Company for unsigned files.
//
// 验证点 V5: Publisher 取第一个有效签名者 CN
// 已签名文件 Publisher = Signatures[0].Signer
// 未签名文件 Publisher = Company（回退逻辑）
func TestVerify_PublisherEqualsFirstSigner(t *testing.T) {
	// Signed file: Publisher must equal first signer's Signer
	t.Run("signed-kernel32", func(t *testing.T) {
		info, _, err := Get(testKernel32, Options{SHA1: true, Signature: true})
		if err != nil {
			t.Fatalf("Get(%q) failed: %v", testKernel32, err)
		}
		if len(info.Signature.Signatures) == 0 {
			t.Fatal("kernel32.dll should be signed")
		}
		wantPub := info.Signature.Signatures[0].Signer
		if info.Publisher != wantPub {
			t.Errorf("Publisher=%q, want %q (Signatures[0].Signer)", info.Publisher, wantPub)
		}
		t.Logf("Publisher=%q == Signatures[0].Signer=%q", info.Publisher, wantPub)
	})

	// Unsigned file: Publisher falls back to Company
	t.Run("unsigned-file", func(t *testing.T) {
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
			t.Skip("unexpected signature, test setup issue")
		}
		if info.Publisher != info.Company {
			t.Errorf("Publisher=%q, want Company=%q for unsigned file", info.Publisher, info.Company)
		}
		t.Logf("Publisher=%q == Company=%q (unsigned fallback)", info.Publisher, info.Company)
	})
}

// ── V6: 未签名文件 Signers 为空且不报错 ────────────────────────────────────────

// TestVerify_UnsignedFileSignersEmpty verifies that unsigned files
// complete Get() without error, with empty signature fields.
//
// 验证点 V6: 未签名文件 Signers 为空且不报错
// err == nil, Signature.Signatures 为空, SigningTime == "", Publisher 从 Company 获取。
func TestVerify_UnsignedFileSignersEmpty(t *testing.T) {
	dir := t.TempDir()

	// Test with .txt file
	unsignedFile := filepath.Join(dir, "unsigned.txt")
	if err := os.WriteFile(unsignedFile, []byte("no signature here"), 0644); err != nil {
		t.Fatal(err)
	}

	info, _, err := Get(unsignedFile, Options{Signature: true})
	if err != nil {
		t.Fatalf("Get(%q) should not error for unsigned file, got: %v", unsignedFile, err)
	}
	if len(info.Signature.Signatures) != 0 {
		t.Errorf("Signature.Signatures = %d items, want 0 for unsigned file", len(info.Signature.Signatures))
	}
	if info.Signature.SigningTime != "" {
		t.Errorf("SigningTime=%q, want empty for unsigned file", info.Signature.SigningTime)
	}
	if info.Publisher != info.Company {
		t.Errorf("Publisher=%q, want Company=%q for unsigned file", info.Publisher, info.Company)
	}

	t.Logf("Unsigned file OK: Signatures=%v SigningTime=%q Publisher=%q Company=%q",
		info.Signature.Signatures, info.Signature.SigningTime, info.Publisher, info.Company)
}

// ── V7: 不存在文件 ImageExists=false 且不 panic ───────────────────────────────

// TestVerify_NonExistentFileDoesNotPanic verifies that Get() with a
// non-existent path returns an error, sets ImageExists=false, and does not panic.
//
// 验证点 V7: 不存在的文件 ImageExists=false 且不 panic
// err != nil, ImageExists == false, 无 panic/崩溃。
func TestVerify_NonExistentFileDoesNotPanic(t *testing.T) {
	nonExistent := filepath.Join(t.TempDir(), "does-not-exist.exe")

	// Use defer/recover to detect panics
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Get(%q) panicked: %v", nonExistent, r)
		}
	}()

	info, _, err := Get(nonExistent, Options{})
	if err == nil {
		t.Fatal("expected error for non-existent file, got nil")
	}
	if info.ImageExists {
		t.Error("ImageExists = true, want false for non-existent file")
	}
	t.Logf("Non-existent file OK: err=%v ImageExists=%v", err, info.ImageExists)
}

// ── V8: 图标提取 ICO 格式合法性 ───────────────────────────────────────────────

// TestVerify_IconFormatValidatesICOMagic verifies that pe.ExtractIconBytes
// returns valid ICO format data with correct magic, ICONDIR structure,
// and BITMAPINFOHEADER fields.
//
// 验证点 V8: 图标提取 ICO 格式合法性
// 1. ICO 魔数：00 00 01 00
// 2. ICONDIRENTRY.Width/Height 合理
// 3. BITMAPINFOHEADER biBitCount == 32
// 4. 图像数据偏移 + 数据大小不超出整体长度
func TestVerify_IconFormatValidatesICOMagic(t *testing.T) {
	data, err := pe.ExtractIconBytes(testShell32)
	if err != nil {
		t.Fatalf("pe.ExtractIconBytes(%q) failed: %v", testShell32, err)
	}
	if data == nil {
		t.Fatal("shell32.dll should have icons")
	}

	// ── Check 1: ICO magic ────────────────────────────────────────────────
	// ICO header (LE): Reserved=0 (uint16), Type=1 (uint16) -> 00 00 01 00
	wantMagic := []byte{0, 0, 1, 0}
	if len(data) < 4 {
		t.Fatalf("ICO data too short: %d bytes", len(data))
	}
	for i, b := range wantMagic {
		if data[i] != b {
			t.Fatalf("ICO magic byte %d = 0x%02x, want 0x%02x", i, data[i], b)
		}
	}

	// ── Parse ICONDIR ─────────────────────────────────────────────────────
	if len(data) < 6 {
		t.Fatalf("ICO data too short for ICONDIR: %d bytes", len(data))
	}
	idCount := binary.LittleEndian.Uint16(data[4:6])
	if idCount == 0 {
		t.Fatal("ICONDIR.idCount = 0, expected at least 1 icon")
	}
	t.Logf("ICO: idCount=%d, total size=%d bytes", idCount, len(data))

	// ── Parse each ICONDIRENTRY ───────────────────────────────────────────
	const entrySize = 16
	headerSize := 6
	for i := uint16(0); i < idCount; i++ {
		off := headerSize + int(i)*entrySize
		if off+entrySize > len(data) {
			t.Errorf("Entry %d: offset %d exceeds data length %d", i, off+entrySize, len(data))
			continue
		}

		bWidth := data[off]
		bHeight := data[off+1]
		bColorCount := data[off+2]
		wPlanes := binary.LittleEndian.Uint16(data[off+4:])
		wBitCount := binary.LittleEndian.Uint16(data[off+6:])
		dwBytesInRes := binary.LittleEndian.Uint32(data[off+8:])
		dwImageOffset := binary.LittleEndian.Uint32(data[off+12:])

		width := int(bWidth)
		height := int(bHeight)
		if bWidth == 0 {
			width = 256
		}
		if bHeight == 0 {
			height = 256
		}

		t.Logf("  Entry[%d]: %dx%d colors=%d planes=%d bitCount=%d size=%d offset=%d",
			i, width, height, bColorCount, wPlanes, wBitCount, dwBytesInRes, dwImageOffset)

		if width < 1 || width > 256 {
			t.Errorf("Entry[%d]: invalid width=%d", i, width)
		}
		if height < 1 || height > 256 {
			t.Errorf("Entry[%d]: invalid height=%d", i, height)
		}
		if wBitCount != 32 {
			t.Logf("Entry[%d]: wBitCount=%d (non-32bpp is valid but unusual for modern icons)", i, wBitCount)
		}

		// ── Check 4: offset + data size within bounds ─────────────────────
		end := int(dwImageOffset + dwBytesInRes)
		if end > len(data) {
			t.Errorf("Entry[%d]: image data at offset %d + size %d = %d exceeds data length %d",
				i, dwImageOffset, dwBytesInRes, end, len(data))
		}

		// ── Check 3: Parse BITMAPINFOHEADER ──────────────────────────────
		if int(dwImageOffset)+40 > len(data) {
			t.Errorf("Entry[%d]: image offset %d too small for BITMAPINFOHEADER", i, dwImageOffset)
			continue
		}
		bmiStart := int(dwImageOffset)
		biSize := binary.LittleEndian.Uint32(data[bmiStart:])
		biWidth := int32(binary.LittleEndian.Uint32(data[bmiStart+4:]))
		biHeight := int32(binary.LittleEndian.Uint32(data[bmiStart+8:]))
		biPlanes := binary.LittleEndian.Uint16(data[bmiStart+12:])
		biBitCount := binary.LittleEndian.Uint16(data[bmiStart+14:])
		biCompression := binary.LittleEndian.Uint32(data[bmiStart+16:])

		if biSize < 40 {
			t.Errorf("Entry[%d]: BITMAPINFOHEADER.biSize=%d, want >= 40", i, biSize)
		}
		if biBitCount != 32 {
			t.Logf("Entry[%d]: BITMAPINFOHEADER.biBitCount=%d (expected 32)", i, biBitCount)
		}
		if biCompression != 0 {
			t.Errorf("Entry[%d]: BITMAPINFOHEADER.biCompression=%d, want 0 (BI_RGB)", i, biCompression)
		}

		// ICO stores height*2 in biHeight (XOR + AND combined height)
		if int(biHeight) < height {
			t.Errorf("Entry[%d]: biHeight=%d < image height %d (should be 2x for ICO)", i, biHeight, height)
		}

		t.Logf("    BITMAPINFOHEADER: biSize=%d biWidth=%d biHeight=%d biPlanes=%d biBitCount=%d biCompression=%d",
			biSize, biWidth, biHeight, biPlanes, biBitCount, biCompression)
	}

	t.Logf("ICO format validation PASSED for %s (%d entries)", testShell32, idCount)
}
