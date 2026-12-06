package engage

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/kitsch-9527/winir-toolbox/internal/engine"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

// compileToStarc 编译源码为 .starc 字节码（镜像 engine/main_test 助手，跨包复制——
// collect_test 无法访问 engine 的 _test 助手）。
func compileToStarc(t *testing.T, src string) []byte {
	t.Helper()
	_, prog, err := starlark.SourceProgramOptions(
		new(syntax.FileOptions), "test.star", []byte(src),
		func(name string) bool { return true },
	)
	if err != nil {
		t.Fatalf("compile source: %v", err)
	}
	var buf bytes.Buffer
	if err := prog.Write(&buf); err != nil {
		t.Fatalf("prog.Write: %v", err)
	}
	return buf.Bytes()
}

// TestRunTBP_KeyBehavior 锁住 RunAny .tbp 密钥行为（重构护栏，基线即绿）：
// - 明文容器传 --key → 忽略 key（key 仅加密时解析），成功
// - 加密容器 + 正确 key → 成功
// - 加密容器 + 空 key → 报错（engage 域仍需 --key）
func TestRunTBP_KeyBehavior(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	keyHex := hex.EncodeToString(key)

	b := &starlarkrt.Bundle{
		Version: 2,
		Entry:   "//main.star",
		Files:   map[string]string{"//main.star": base64.StdEncoding.EncodeToString(compileToStarc(t, `result = 1`))},
		Stdlib:  map[string]string{},
	}

	t.Run("plaintext ignores key", func(t *testing.T) {
		data, err := starlarkrt.EncodeTBP(b)
		if err != nil {
			t.Fatalf("EncodeTBP: %v", err)
		}
		path := filepath.Join(t.TempDir(), "plain.tbp")
		if err := os.WriteFile(path, data, 0644); err != nil {
			t.Fatalf("write: %v", err)
		}
		tbpKey = keyHex // 明文容器传 --key 应被忽略（OpenTBP 明文分支不碰 keyHex）
		env, err := engine.NewStarlarkEnv("en")
		if err != nil {
			t.Fatalf("NewStarlarkEnv: %v", err)
		}
		if err := env.RunAny(path, nil, tbpKey); err != nil {
			t.Fatalf("RunAny(plaintext with key): %v", err)
		}
	})

	t.Run("encrypted with key", func(t *testing.T) {
		data, err := starlarkrt.EncryptTBP(b, key)
		if err != nil {
			t.Fatalf("EncryptTBP: %v", err)
		}
		path := filepath.Join(t.TempDir(), "enc.tbp")
		if err := os.WriteFile(path, data, 0644); err != nil {
			t.Fatalf("write: %v", err)
		}
		tbpKey = keyHex
		env, err := engine.NewStarlarkEnv("en")
		if err != nil {
			t.Fatalf("NewStarlarkEnv: %v", err)
		}
		if err := env.RunAny(path, nil, tbpKey); err != nil {
			t.Fatalf("RunAny(encrypted with key): %v", err)
		}
	})

	t.Run("encrypted without key errors", func(t *testing.T) {
		data, err := starlarkrt.EncryptTBP(b, key)
		if err != nil {
			t.Fatalf("EncryptTBP: %v", err)
		}
		path := filepath.Join(t.TempDir(), "enc.tbp")
		if err := os.WriteFile(path, data, 0644); err != nil {
			t.Fatalf("write: %v", err)
		}
		tbpKey = ""
		env, err := engine.NewStarlarkEnv("en")
		if err != nil {
			t.Fatalf("NewStarlarkEnv: %v", err)
		}
		if err := env.RunAny(path, nil, tbpKey); err == nil {
			t.Fatal("RunAny(encrypted without key) should error, got nil")
		}
	})
}
