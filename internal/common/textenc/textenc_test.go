package textenc

import (
	"strings"
	"testing"
)

// ── Decode（层2 文本解码语义，自 internal/engine/enc_test.go 迁移）───────────────
//
// 契约：auto = BOM 检测（UTF-8/UTF-16 LE/BE）→ 无 BOM 试 UTF-8 → GBK 兜底 +
// warnings:["encoding_fallback"]；errors=replace（默认，坏字节→U+FFFD 不中断）/
// strict（坏字节报错）。

func TestDecode_Auto_UTF8(t *testing.T) {
	out, warns, err := Decode([]byte("hello 中文"), "auto", "replace")
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out != "hello 中文" {
		t.Errorf("auto utf8 = %q, want %q", out, "hello 中文")
	}
	if len(warns) != 0 {
		t.Errorf("auto utf8 warnings = %v, want none", warns)
	}
}

func TestDecode_Auto_UTF8BOM(t *testing.T) {
	data := append([]byte{0xEF, 0xBB, 0xBF}, []byte("hi")...)
	out, _, err := Decode(data, "auto", "replace")
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out != "hi" {
		t.Errorf("auto utf8 BOM = %q, want %q（BOM 应剥除）", out, "hi")
	}
}

func TestDecode_Auto_UTF16LE(t *testing.T) {
	// "中" U+4E2D UTF-16LE = 2D 4E，前带 FF FE BOM
	out, _, err := Decode([]byte{0xFF, 0xFE, 0x2D, 0x4E}, "auto", "replace")
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out != "中" {
		t.Errorf("auto utf16le = %q, want 中", out)
	}
}

func TestDecode_Auto_UTF16BE(t *testing.T) {
	out, _, err := Decode([]byte{0xFE, 0xFF, 0x4E, 0x2D}, "auto", "replace")
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out != "中" {
		t.Errorf("auto utf16be = %q, want 中", out)
	}
}

func TestDecode_Auto_GBKFallback(t *testing.T) {
	// "中文" GBK = D6 D0 CE ，无 BOM 且非合法 UTF-8 → GBK 兜底 + encoding_fallback
	out, warns, err := Decode([]byte{0xD6, 0xD0, 0xCE, 0xC4}, "auto", "replace")
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out != "中文" {
		t.Errorf("auto gbk fallback = %q, want 中文", out)
	}
	if len(warns) != 1 || warns[0] != "encoding_fallback" {
		t.Errorf("warnings = %v, want [encoding_fallback]", warns)
	}
}

func TestDecode_Explicit_GBK(t *testing.T) {
	out, _, err := Decode([]byte{0xD6, 0xD0}, "gbk", "replace")
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out != "中" {
		t.Errorf("gbk = %q, want 中", out)
	}
}

func TestDecode_Explicit_CP850(t *testing.T) {
	// CP850 0x82 = é
	out, _, err := Decode([]byte{0x82}, "cp850", "replace")
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out != "é" {
		t.Errorf("cp850 = %q, want é", out)
	}
}

func TestDecode_Replace_BadUTF8(t *testing.T) {
	// 坏字节 0x80 → replace 模式 U+FFFD 不中断（现场契约）
	out, _, err := Decode([]byte{'a', 0x80, 'b'}, "utf8", "replace")
	if err != nil {
		t.Fatalf("replace 模式不应报错: %v", err)
	}
	if !strings.ContainsRune(out, '�') {
		t.Errorf("replace = %q, want 含 U+FFFD", out)
	}
}

func TestDecode_Strict_BadUTF8(t *testing.T) {
	_, _, err := Decode([]byte{'a', 0x80, 'b'}, "utf8", "strict")
	if err == nil {
		t.Fatal("strict 模式坏字节应报错")
	}
	if !strings.Contains(err.Error(), "strict") {
		t.Errorf("err = %v, want mention strict", err)
	}
}

func TestDecode_UnknownEncoding(t *testing.T) {
	if _, _, err := Decode([]byte("x"), "shiftjis", "replace"); err == nil {
		t.Fatal("未知编码应报错")
	}
}

// TestDecode_Auto_UTF8_TruncatedRune 契约：peek 边界切在多字节字符中间时，
// 不应把合法 UTF-8 误判为 GBK 兜底（auto 语义；512 字节采样截断非编码信号）。
func TestDecode_Auto_UTF8_TruncatedRune(t *testing.T) {
	// 170 个"中"（510B）+ 'x'（1B）+ 又 1 个"中"的首 2 字节 = 513B 头部，取前 512B →
	// 末尾 E4 B8 是"中"的截断前缀，utf8.Valid 为 false，但主体是合法 UTF-8。
	head := append([]byte(strings.Repeat("中", 170)), 'x')
	head = append(head, []byte{0xE4, 0xB8}...) // "中" = E4 B8 AD，截去末字节
	if len(head) != 513 {
		t.Fatalf("head len = %d, want 513", len(head))
	}
	head = head[:512]
	res, err := Resolve("auto", head)
	if err != nil {
		t.Fatalf("Resolve auto: %v", err)
	}
	if res.Name != "utf8" {
		t.Errorf("name = %q, want utf8（截断不应误判 gbk）", res.Name)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %v, want none（UTF-8 截断非兜底）", res.Warnings)
	}
}

// ── 循环一致性 ──────────────────────────────────────────────────────────────

func TestEncode_GBK_DecodeRoundtrip(t *testing.T) {
	enc, err := Encode("中文", "gbk")
	if err != nil {
		t.Fatalf("Encode gbk: %v", err)
	}
	want := []byte{0xD6, 0xD0, 0xCE, 0xC4}
	for i := range want {
		if enc[i] != want[i] {
			t.Fatalf("gbk bytes = % x, want % x", enc, want)
		}
	}
	out, _, err := Decode(enc, "gbk", "replace")
	if err != nil {
		t.Fatalf("Decode gbk: %v", err)
	}
	if out != "中文" {
		t.Errorf("roundtrip = %q, want 中文", out)
	}
}

func TestNames_LookupAllResolvable(t *testing.T) {
	for _, name := range Names() {
		if Lookup(name) == nil {
			t.Errorf("Names() 含 %q，但 Lookup 不可解析", name)
		}
	}
	if len(Names()) != 9 {
		t.Errorf("Names() = %d 项, want 9", len(Names()))
	}
}

func TestLookup_UnknownNil(t *testing.T) {
	if Lookup("shiftjis") != nil {
		t.Error("未知编码应返回 nil")
	}
}
