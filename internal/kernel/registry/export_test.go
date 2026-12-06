package reg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"golang.org/x/text/encoding/unicode"
)

const testKeyPrefix = "Software\\winirtest"

// testExportSetup creates a temporary registry key for testing, cleaning up any leftover
// from a previous failed run. Returns the open key handle and the full key path.
// The caller MUST close the key handle and register cleanup (or use defer).
func testExportSetup(t *testing.T, name string) (registry.Key, string) {
	t.Helper()
	fullPath := testKeyPrefix + "_" + name

	// Clean up any leftover from a previous aborted run
	_ = registry.DeleteKey(registry.CURRENT_USER, fullPath)

	k, _, err := registry.CreateKey(registry.CURRENT_USER, fullPath,
		registry.SET_VALUE|registry.CREATE_SUB_KEY)
	if err != nil {
		t.Fatalf("CreateKey(%s): %v", fullPath, err)
	}
	return k, fullPath
}

// decodeRegFile reads a .reg file and decodes it from UTF-16LE to a Go string for verification.
func decodeRegFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", path, err)
	}

	if len(data) < 2 || data[0] != 0xFF || data[1] != 0xFE {
		t.Fatal("missing UTF-16LE BOM")
	}

	dec := unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM).NewDecoder()
	out, err := dec.Bytes(data[2:])
	if err != nil {
		t.Fatalf("UTF-16LE decode: %v", err)
	}
	return string(out)
}

// ---------------------------------------------------------------------------
// Test 1: Export empty key -- should produce header + empty key line
// ---------------------------------------------------------------------------

func TestExport_EmptyKey(t *testing.T) {
	k, fullPath := testExportSetup(t, "EmptyKey")
	k.Close()
	t.Cleanup(func() { _ = registry.DeleteKey(registry.CURRENT_USER, fullPath) })

	outPath := filepath.Join(t.TempDir(), "export.reg")

	if err := Export(registry.CURRENT_USER, fullPath, outPath, false); err != nil {
		t.Fatalf("Export failed: %v", err)
	}

	content := decodeRegFile(t, outPath)

	if !strings.Contains(content, "Windows Registry Editor Version 5.00") {
		t.Error("missing version header")
	}

	expectedKey := "[HKEY_CURRENT_USER\\" + fullPath + "]"
	if !strings.Contains(content, expectedKey) {
		t.Errorf("missing key %q in output:\n%s", expectedKey, content)
	}
}

// ---------------------------------------------------------------------------
// Test 2: Export REG_SZ value
// ---------------------------------------------------------------------------

func TestExport_REG_SZ(t *testing.T) {
	k, fullPath := testExportSetup(t, "RegSZ")
	if err := k.SetStringValue("TestValue", "hello world"); err != nil {
		t.Fatalf("SetStringValue: %v", err)
	}
	k.Close()
	t.Cleanup(func() { _ = registry.DeleteKey(registry.CURRENT_USER, fullPath) })

	outPath := filepath.Join(t.TempDir(), "export.reg")
	if err := Export(registry.CURRENT_USER, fullPath, outPath, false); err != nil {
		t.Fatalf("Export failed: %v", err)
	}

	content := decodeRegFile(t, outPath)

	if !strings.Contains(content, `"TestValue"="hello world"`) {
		t.Errorf("missing REG_SZ value in output:\n%s", content)
	}
}

// ---------------------------------------------------------------------------
// Test 3: Export REG_DWORD value
// ---------------------------------------------------------------------------

func TestExport_REG_DWORD(t *testing.T) {
	k, fullPath := testExportSetup(t, "RegDWORD")
	if err := k.SetDWordValue("DwordVal", 0x12345678); err != nil {
		t.Fatalf("SetDWordValue: %v", err)
	}
	k.Close()
	t.Cleanup(func() { _ = registry.DeleteKey(registry.CURRENT_USER, fullPath) })

	outPath := filepath.Join(t.TempDir(), "export.reg")
	if err := Export(registry.CURRENT_USER, fullPath, outPath, false); err != nil {
		t.Fatalf("Export failed: %v", err)
	}

	content := decodeRegFile(t, outPath)

	if !strings.Contains(content, `"DwordVal"=dword:12345678`) {
		t.Errorf("missing REG_DWORD value in output:\n%s", content)
	}
}

// ---------------------------------------------------------------------------
// Test 4: Export REG_BINARY value
// ---------------------------------------------------------------------------

func TestExport_REG_BINARY(t *testing.T) {
	k, fullPath := testExportSetup(t, "RegBinary")
	binData := []byte{0x01, 0x02, 0x03, 0xFF, 0xFE}
	if err := k.SetBinaryValue("BinVal", binData); err != nil {
		t.Fatalf("SetBinaryValue: %v", err)
	}
	k.Close()
	t.Cleanup(func() { _ = registry.DeleteKey(registry.CURRENT_USER, fullPath) })

	outPath := filepath.Join(t.TempDir(), "export.reg")
	if err := Export(registry.CURRENT_USER, fullPath, outPath, false); err != nil {
		t.Fatalf("Export failed: %v", err)
	}

	content := decodeRegFile(t, outPath)

	if !strings.Contains(content, `"BinVal"=hex:01,02,03,FF,FE`) {
		t.Errorf("missing REG_BINARY value in output:\n%s", content)
	}
}

// ---------------------------------------------------------------------------
// Test 5: Export multiple value types under the same key
// ---------------------------------------------------------------------------

func TestExport_MultipleValues(t *testing.T) {
	k, fullPath := testExportSetup(t, "MultiVal")
	if err := k.SetStringValue("StringVal", "hello"); err != nil {
		t.Fatalf("SetStringValue: %v", err)
	}
	if err := k.SetDWordValue("DwordVal", 42); err != nil {
		t.Fatalf("SetDWordValue: %v", err)
	}
	if err := k.SetBinaryValue("BinVal", []byte{0xAA, 0xBB}); err != nil {
		t.Fatalf("SetBinaryValue: %v", err)
	}
	k.Close()
	t.Cleanup(func() { _ = registry.DeleteKey(registry.CURRENT_USER, fullPath) })

	outPath := filepath.Join(t.TempDir(), "export.reg")
	if err := Export(registry.CURRENT_USER, fullPath, outPath, false); err != nil {
		t.Fatalf("Export failed: %v", err)
	}

	content := decodeRegFile(t, outPath)

	checks := []string{
		`"StringVal"="hello"`,
		`"DwordVal"=dword:0000002A`,
		`"BinVal"=hex:AA,BB`,
	}
	for _, c := range checks {
		if !strings.Contains(content, c) {
			t.Errorf("missing %q in output:\n%s", c, content)
		}
	}
}

// ---------------------------------------------------------------------------
// Test 6: Recursive export of subkeys
// ---------------------------------------------------------------------------

func TestExport_RecursiveSubKeys(t *testing.T) {
	k, fullPath := testExportSetup(t, "Recursive")
	if err := k.SetStringValue("RootVal", "root"); err != nil {
		t.Fatalf("SetStringValue root: %v", err)
	}
	k.Close()

	// Create a subkey with its own value
	subPath := fullPath + "\\SubKey"
	sub, _, err := registry.CreateKey(registry.CURRENT_USER, subPath, registry.SET_VALUE)
	if err != nil {
		t.Fatalf("CreateKey subkey: %v", err)
	}
	if err := sub.SetStringValue("SubVal", "sub"); err != nil {
		t.Fatalf("SetStringValue sub: %v", err)
	}
	sub.Close()

	t.Cleanup(func() { _ = registry.DeleteKey(registry.CURRENT_USER, fullPath) })

	outPath := filepath.Join(t.TempDir(), "export.reg")
	if err := Export(registry.CURRENT_USER, fullPath, outPath, false); err != nil {
		t.Fatalf("Export failed: %v", err)
	}

	content := decodeRegFile(t, outPath)

	expectedRoot := "[HKEY_CURRENT_USER\\" + fullPath + "]"
	expectedSub := "[HKEY_CURRENT_USER\\" + subPath + "]"

	if !strings.Contains(content, expectedRoot) {
		t.Errorf("missing root key %q", expectedRoot)
	}
	if !strings.Contains(content, expectedSub) {
		t.Errorf("missing subkey %q", expectedSub)
	}
	if !strings.Contains(content, `"RootVal"="root"`) {
		t.Errorf("missing root value")
	}
	if !strings.Contains(content, `"SubVal"="sub"`) {
		t.Errorf("missing sub value")
	}
}

// ---------------------------------------------------------------------------
// Test 7: Key not found -- should return error
// ---------------------------------------------------------------------------

func TestExport_KeyNotFound(t *testing.T) {
	outPath := filepath.Join(t.TempDir(), "export.reg")
	err := Export(registry.CURRENT_USER, "Software\\NonExistent_TestKey_XYZ", outPath, false)
	if err == nil {
		t.Fatal("expected error for nonexistent key, got nil")
	}
}

// ---------------------------------------------------------------------------
// Test 8: ExportWithAccess with extraAccess=0 behaves like Export
// ---------------------------------------------------------------------------

func TestExportWithAccess_ZeroExtra(t *testing.T) {
	k, fullPath := testExportSetup(t, "EwaZero")
	if err := k.SetStringValue("DisplayName", "TestApp"); err != nil {
		t.Fatalf("SetStringValue: %v", err)
	}
	if err := k.SetDWordValue("Version", 1); err != nil {
		t.Fatalf("SetDWordValue: %v", err)
	}
	k.Close()
	t.Cleanup(func() { _ = registry.DeleteKey(registry.CURRENT_USER, fullPath) })

	outPath := filepath.Join(t.TempDir(), "export.reg")
	if err := ExportWithAccess(registry.CURRENT_USER, fullPath, outPath, 0, false); err != nil {
		t.Fatalf("ExportWithAccess failed: %v", err)
	}

	content := decodeRegFile(t, outPath)
	if !strings.Contains(content, `"DisplayName"="TestApp"`) {
		t.Errorf("missing DisplayName value:\n%s", content)
	}
}

// ---------------------------------------------------------------------------
// Test 9: String escaping (backslash, double quote, newline, carriage return)
// ---------------------------------------------------------------------------

func TestExport_StringEscaping(t *testing.T) {
	k, fullPath := testExportSetup(t, "StringEsc")

	specialStr := "C:\\Program Files\\\nline2\r\nend"
	if err := k.SetStringValue("EscapeTest", specialStr); err != nil {
		t.Fatalf("SetStringValue: %v", err)
	}
	k.Close()
	t.Cleanup(func() { _ = registry.DeleteKey(registry.CURRENT_USER, fullPath) })

	outPath := filepath.Join(t.TempDir(), "export.reg")
	if err := Export(registry.CURRENT_USER, fullPath, outPath, false); err != nil {
		t.Fatalf("Export failed: %v", err)
	}

	content := decodeRegFile(t, outPath)

	var expectedBuf strings.Builder
	expectedBuf.WriteString(`"EscapeTest"="`)
	expectedBuf.WriteString(`C:\\Program Files\\`)
	expectedBuf.WriteString(`\n`)
	expectedBuf.WriteString(`line2`)
	expectedBuf.WriteString(`\r\n`)
	expectedBuf.WriteString(`end"`)

	if !strings.Contains(content, expectedBuf.String()) {
		t.Errorf("missing correctly escaped string in output.\nLooking for: %s\n\nGot:\n%s",
			expectedBuf.String(), content)
	}
}

// ---------------------------------------------------------------------------
// Test 10: skip_errors=true — skip inaccessible subkey, continue exporting
// Test 11: skip_errors=false — return error on inaccessible subkey
// ---------------------------------------------------------------------------

func TestExport_SkipErrors_DeniedSubkey(t *testing.T) {
	// Create parent key and subkeys
	k, parentPath := testExportSetup(t, "SkipErrors")

	// GoodSub — accessible
	goodPath := parentPath + "\\GoodSub"
	gk, _, err := registry.CreateKey(k, goodPath, registry.SET_VALUE)
	if err != nil {
		t.Fatalf("CreateKey GoodSub: %v", err)
	}
	if err := gk.SetStringValue("Data", "visible"); err != nil {
		t.Fatalf("SetStringValue GoodSub: %v", err)
	}
	gk.Close()

	// DeniedSub — will be locked with deny-all DACL.
	// Keep the WRITE_DAC handle open for later ACL restoration.
	deniedPath := parentPath + "\\DeniedSub"
	dk, _, err := registry.CreateKey(k, deniedPath, registry.SET_VALUE|windows.WRITE_DAC)
	if err != nil {
		t.Fatalf("CreateKey DeniedSub: %v", err)
	}
	if err := dk.SetStringValue("Secret", "hidden"); err != nil {
		t.Fatalf("SetStringValue DeniedSub: %v", err)
	}

	// Close parent handle (the subkey handles are independent)
	k.Close()

	// Apply deny-all DACL — lock DeniedSub from any new opens
	denyKeyDACL(t, dk)

	// On exit: restore ACL, clean up subkeys, then let testExportSetup delete parent
	t.Cleanup(func() {
		restoreKeyDACL(t, dk)
		dk.Close()
		_ = registry.DeleteKey(registry.CURRENT_USER, deniedPath)
		_ = registry.DeleteKey(registry.CURRENT_USER, goodPath)
	})

	// === skip_errors=true: should succeed, only GoodSub data visible ===
	outPath1 := filepath.Join(t.TempDir(), "export_skip_true.reg")
	err = ExportWithAccess(registry.CURRENT_USER, parentPath, outPath1, 0, true)
	if err != nil {
		t.Fatalf("ExportWithAccess(skipErrors=true): %v", err)
	}
	content := decodeRegFile(t, outPath1)
	if !strings.Contains(content, `"Data"="visible"`) {
		t.Error("output should contain accessible subkey (GoodSub)")
	}
	if strings.Contains(content, `"Secret"="hidden"`) {
		t.Error("output should NOT contain denied subkey (DeniedSub)")
	}

	// === skip_errors=false: should return error on inaccessible subkey ===
	outPath2 := filepath.Join(t.TempDir(), "export_skip_false.reg")
	err = ExportWithAccess(registry.CURRENT_USER, parentPath, outPath2, 0, false)
	if err == nil {
		t.Error("ExportWithAccess(skipErrors=false) should return error, got nil")
	}
}

// denyKeyDACL replaces the key's DACL with a deny-all entry for Everyone.
// The caller must keep the key handle open — after this call, no new opens
// succeed (including from the same process).
func denyKeyDACL(t *testing.T, key registry.Key) {
	t.Helper()

	trustee := windows.TRUSTEE{
		TrusteeForm:  windows.TRUSTEE_IS_NAME,
		TrusteeType:  windows.TRUSTEE_IS_WELL_KNOWN_GROUP,
		TrusteeValue: windows.TrusteeValueFromString("EVERYONE"),
	}
	ea := windows.EXPLICIT_ACCESS{
		AccessPermissions: windows.GENERIC_ALL,
		AccessMode:        windows.DENY_ACCESS,
		Inheritance:       windows.NO_INHERITANCE,
		Trustee:           trustee,
	}
	acl, err := windows.ACLFromEntries([]windows.EXPLICIT_ACCESS{ea}, nil)
	if err != nil {
		t.Fatalf("deny ACLFromEntries: %v", err)
	}

	if err := windows.SetSecurityInfo(
		windows.Handle(key),
		windows.SE_REGISTRY_KEY,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
		nil, nil, acl, nil,
	); err != nil {
		t.Fatalf("deny SetSecurityInfo: %v", err)
	}
}

// restoreKeyDACL replaces the key's DACL with a grant-all entry for Everyone,
// undoing the effect of denyKeyDACL. The caller must still hold a handle with
// WRITE_DAC access (the same one passed to denyKeyDACL).
func restoreKeyDACL(t *testing.T, key registry.Key) {
	t.Helper()

	trustee := windows.TRUSTEE{
		TrusteeForm:  windows.TRUSTEE_IS_NAME,
		TrusteeType:  windows.TRUSTEE_IS_WELL_KNOWN_GROUP,
		TrusteeValue: windows.TrusteeValueFromString("EVERYONE"),
	}
	ea := windows.EXPLICIT_ACCESS{
		AccessPermissions: windows.GENERIC_ALL,
		AccessMode:        windows.GRANT_ACCESS,
		Inheritance:       windows.NO_INHERITANCE,
		Trustee:           trustee,
	}
	acl, err := windows.ACLFromEntries([]windows.EXPLICIT_ACCESS{ea}, nil)
	if err != nil {
		t.Logf("restore ACLFromEntries: %v", err)
		return
	}

	// NOTE: no PROTECTED flag — allow parent inheritance to apply
	if err := windows.SetSecurityInfo(
		windows.Handle(key),
		windows.SE_REGISTRY_KEY,
		windows.DACL_SECURITY_INFORMATION,
		nil, nil, acl, nil,
	); err != nil {
		t.Logf("restore SetSecurityInfo: %v", err)
	}
}
