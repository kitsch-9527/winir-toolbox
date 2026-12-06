package stdio

import (
	"bytes"
	"strings"
	"testing"

	"golang.org/x/text/encoding/simplifiedchinese"
)

func TestGBKWriter_EncodesChinese(t *testing.T) {
	var buf bytes.Buffer
	w := GBKWriter(&buf)

	input := "应急响应基础采集"
	_, err := w.Write([]byte(input))
	if err != nil {
		t.Fatalf("GBKWriter.Write failed: %v", err)
	}

	got := buf.Bytes()
	// Decode back to verify it's valid GBK
	decoded, err := simplifiedchinese.GBK.NewDecoder().Bytes(got)
	if err != nil {
		t.Fatalf("GBK decode failed: %v", err)
	}
	if string(decoded) != input {
		t.Errorf("GBKWriter roundtrip: got %q, want %q", decoded, input)
	}
}

func TestGBKWriter_PassesThroughASCII(t *testing.T) {
	var buf bytes.Buffer
	w := GBKWriter(&buf)

	input := "hello world 123 !@#"
	_, err := w.Write([]byte(input))
	if err != nil {
		t.Fatalf("GBKWriter.Write failed: %v", err)
	}

	got := buf.String()
	// ASCII should be identical in UTF-8 and GBK
	if got != input {
		t.Errorf("ASCII passthrough: got %q, want %q", got, input)
	}
}

func TestGBKWriter_WrapsWriter(t *testing.T) {
	// Ensure the wrapped writer receives data
	var buf bytes.Buffer
	w := GBKWriter(&buf)

	written, err := w.Write([]byte("test"))
	if err != nil {
		t.Fatalf("GBKWriter.Write failed: %v", err)
	}
	if written != 4 {
		t.Errorf("write count: got %d, want 4", written)
	}
	if !strings.Contains(buf.String(), "test") {
		t.Errorf("GBKWriter didn't write to underlying writer, got: %q", buf.String())
	}
}

func TestEncodingWriter_UTF8Passthrough(t *testing.T) {
	var buf bytes.Buffer
	w := EncodingWriter(&buf, utf8)

	// utf8 is passthrough — should return the same writer without transform
	input := "应急响应基础采集"
	_, err := w.Write([]byte(input))
	if err != nil {
		t.Fatalf("EncodingWriter(utf8).Write failed: %v", err)
	}

	got := buf.String()
	if got != input {
		t.Errorf("UTF-8 passthrough changed data: got %q, want %q", got, input)
	}
}

func TestEncodingWriter_GBKEqualsGBKWriter(t *testing.T) {
	var buf1, buf2 bytes.Buffer

	w1 := GBKWriter(&buf1)
	w2 := EncodingWriter(&buf2, gbk)

	input := "应急响应基础采集"
	if _, err := w1.Write([]byte(input)); err != nil {
		t.Fatal(err)
	}
	if _, err := w2.Write([]byte(input)); err != nil {
		t.Fatal(err)
	}

	got1 := buf1.Bytes()
	got2 := buf2.Bytes()
	if !bytes.Equal(got1, got2) {
		t.Errorf("EncodingWriter(gbk) != GBKWriter: %x vs %x", got1, got2)
	}
}

func TestEncodingWriter_UnknownEncodingFallback(t *testing.T) {
	var buf bytes.Buffer
	w := EncodingWriter(&buf, "unknown")

	input := "hello"
	_, err := w.Write([]byte(input))
	if err != nil {
		t.Fatalf("EncodingWriter(unknown).Write failed: %v", err)
	}

	got := buf.String()
	if got != input {
		t.Errorf("unknown encoding should fallback to passthrough, got %q", got)
	}
}
