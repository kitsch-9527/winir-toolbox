package registry

import (
	"testing"

	"golang.org/x/sys/windows"
)

// ── FormatRegistryValue（纯函数，自 legacy collectors/registry 原样迁移）────────────

func TestFormatRegistryValue_DWORD(t *testing.T) {
	data := []byte{0x8C, 0x1B, 0x00, 0x00} // little-endian 7052
	got := FormatRegistryValue(data, windows.REG_DWORD)
	if got != "7052" {
		t.Errorf("FormatRegistryValue(DWORD=7052) = %q, want %q", got, "7052")
	}
}

func TestFormatRegistryValue_QWORD(t *testing.T) {
	data := []byte{0xD2, 0x02, 0x96, 0x49, 0x00, 0x00, 0x00, 0x00} // 1234567890 LE
	got := FormatRegistryValue(data, windows.REG_QWORD)
	if got != "1234567890" {
		t.Errorf("FormatRegistryValue(QWORD=1234567890) = %q, want %q", got, "1234567890")
	}
}

func TestFormatRegistryValue_SZ(t *testing.T) {
	data := []byte{'H', 0, 'e', 0, 'l', 0, 'l', 0, 'o', 0, 0, 0}
	got := FormatRegistryValue(data, windows.REG_SZ)
	if got != "Hello" {
		t.Errorf("FormatRegistryValue(SZ=Hello) = %q, want %q", got, "Hello")
	}
}

func TestFormatRegistryValue_EXPAND_SZ(t *testing.T) {
	data := []byte{'%', 0, 'P', 0, 'A', 0, 'T', 0, 'H', 0, '%', 0, 0, 0}
	got := FormatRegistryValue(data, windows.REG_EXPAND_SZ)
	if got != "%PATH%" {
		t.Errorf("FormatRegistryValue(EXPAND_SZ=%%PATH%%) = %q, want %q", got, "%PATH%")
	}
}

func TestFormatRegistryValue_BINARY_Empty(t *testing.T) {
	got := FormatRegistryValue([]byte{}, windows.REG_BINARY)
	if got != "(empty)" {
		t.Errorf("FormatRegistryValue(BINARY empty) = %q, want %q", got, "(empty)")
	}
}

func TestFormatRegistryValue_BINARY_NonEmpty(t *testing.T) {
	data := []byte{0xDE, 0xAD, 0xBE, 0xEF}
	got := FormatRegistryValue(data, windows.REG_BINARY)
	if got != "DE AD BE EF" {
		t.Errorf("FormatRegistryValue(BINARY=DEADBEEF) = %q, want %q", got, "DE AD BE EF")
	}
}

func TestFormatRegistryValue_MULTI_SZ(t *testing.T) {
	// "A\0\0" "B\0\0" → "A, B"
	data := []byte{'A', 0, 0, 0, 'B', 0, 0, 0}
	got := FormatRegistryValue(data, windows.REG_MULTI_SZ)
	if got != "A, B" {
		t.Errorf("FormatRegistryValue(MULTI_SZ) = %q, want %q", got, "A, B")
	}
}

func TestFormatRegistryValue_NONE(t *testing.T) {
	got := FormatRegistryValue([]byte{0, 0}, windows.REG_NONE)
	if got != "(empty)" {
		t.Errorf("FormatRegistryValue(NONE) = %q, want %q", got, "(empty)")
	}
}

func TestFormatRegistryValue_UnknownType(t *testing.T) {
	got := FormatRegistryValue([]byte{0x01, 0x02}, 99) // REG_LINK (6) or any unknown
	if got != "01 02" {
		t.Errorf("FormatRegistryValue(unknown type) = %q, want %q", got, "01 02")
	}
}

func TestFormatRegistryValue_ZeroBytes(t *testing.T) {
	got := FormatRegistryValue(nil, windows.REG_DWORD)
	if got != "(empty)" {
		t.Errorf("FormatRegistryValue(nil data) = %q, want %q", got, "(empty)")
	}
}
