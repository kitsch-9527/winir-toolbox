package engine

import (
	"testing"

	"go.starlark.net/starlark"
)

// TestEncodingBuiltins_ErrorPaths 覆盖 encoding_decode / encoding_encode 的
// 坏参数与未知编码分支（正常路径由 starlark/tests/encoding.star 覆盖）。
func TestEncodingBuiltins_ErrorPaths(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	thread := &starlark.Thread{Name: "encoding-test"}

	t.Run("decode_rejects_string", func(t *testing.T) {
		_, err := env.starlarkEncodingDecode(thread, nil,
			starlark.Tuple{starlark.String("not-bytes")}, nil)
		if err == nil {
			t.Fatal("encoding_decode should reject str data")
		}
	})

	t.Run("decode_unknown_encoding", func(t *testing.T) {
		_, err := env.starlarkEncodingDecode(thread, nil,
			starlark.Tuple{starlark.Bytes("x")},
			[]starlark.Tuple{{starlark.String("encoding"), starlark.String("no-such-encoding")}})
		if err == nil {
			t.Fatal("encoding_decode should reject unknown encoding")
		}
	})

	t.Run("encode_unknown_encoding", func(t *testing.T) {
		_, err := env.starlarkEncodingEncode(thread, nil,
			starlark.Tuple{starlark.String("x")},
			[]starlark.Tuple{{starlark.String("encoding"), starlark.String("no-such-encoding")}})
		if err == nil {
			t.Fatal("encoding_encode should reject unknown encoding")
		}
	})

	t.Run("roundtrip", func(t *testing.T) {
		enc, err := env.starlarkEncodingEncode(thread, nil,
			starlark.Tuple{starlark.String("你好")},
			[]starlark.Tuple{{starlark.String("encoding"), starlark.String("gbk")}})
		if err != nil {
			t.Fatalf("encoding_encode(gbk): %v", err)
		}
		raw, ok := enc.(starlark.Bytes)
		if !ok {
			t.Fatalf("encode result = %T, want starlark.Bytes", enc)
		}
		dec, err := env.starlarkEncodingDecode(thread, nil,
			starlark.Tuple{raw},
			[]starlark.Tuple{{starlark.String("encoding"), starlark.String("gbk")}})
		if err != nil {
			t.Fatalf("encoding_decode(gbk): %v", err)
		}
		if got := string(dec.(starlark.String)); got != "你好" {
			t.Fatalf("roundtrip = %q, want 你好", got)
		}
	})
}
