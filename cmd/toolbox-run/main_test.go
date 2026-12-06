package main

import (
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

// compileToStarc 编译源码为 .starc 字节码（镜像 engine 测试助手，跨包复制——
// main_test 无法访问 engine 的 _test 助手）。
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

// TestRunEntry_StarScript 验证 runEntry 对 .star 源码入口走 RunScript（dev 模式）。
func TestRunEntry_StarScript(t *testing.T) {
	langFlag = "en"
	entry := filepath.Join(t.TempDir(), "main.star")
	if err := os.WriteFile(entry, []byte(`result = 42`), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := runEntry(entry, nil); err != nil {
		t.Fatalf("runEntry(.star): %v", err)
	}
}

// TestRunEntry_ArgvPassthrough 验证 runEntry 把 argv（`--` 之后的尾参）透传给入口
// predeclared：入口能看到 argv 列表；错误 argv 触发 fail → 报错。
func TestRunEntry_ArgvPassthrough(t *testing.T) {
	langFlag = "en"
	entry := filepath.Join(t.TempDir(), "argv.star")
	src := `result = "ok" if argv == ["foo", "bar"] else fail("CONFIG_BAD_CHOICE", "usage", key = "argv", msg = "argv mismatch: " + str(argv))`
	if err := os.WriteFile(entry, []byte(src), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := runEntry(entry, []string{"foo", "bar"}); err != nil {
		t.Fatalf("runEntry(argv passthrough): %v", err)
	}
	if err := runEntry(entry, []string{"wrong"}); err == nil {
		t.Fatal("expected error when argv mismatches, got nil")
	}
}

// TestRunEntry_TBPFile 验证 runEntry 对 .tbp 容器走 RunTBPFile（delivery 模式）。
func TestRunEntry_TBPFile(t *testing.T) {
	langFlag = "en"
	b := &starlarkrt.Bundle{
		Version: 2,
		Entry:   "//main.star",
		Role:    string(starlarkrt.RoleRun), // 纯 run 脚本；Role 空会在 SetRun 下保守拦截
		Files:   map[string]string{"//main.star": base64.StdEncoding.EncodeToString(compileToStarc(t, `result = 7`))},
		Stdlib:  map[string]string{},
	}
	data, err := starlarkrt.EncodeTBP(b)
	if err != nil {
		t.Fatalf("EncodeTBP: %v", err)
	}
	path := filepath.Join(t.TempDir(), "cli.tbp")
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := runEntry(path, nil); err != nil {
		t.Fatalf("runEntry(.tbp): %v", err)
	}
}

// TestRunEntry_EncryptedTBP_Errors 验证加密 .tbp → 报错（run 不提供 --key，解密属 engage 域）。
func TestRunEntry_EncryptedTBP_Errors(t *testing.T) {
	langFlag = "en"
	b := &starlarkrt.Bundle{
		Version: 2,
		Entry:   "//main.star",
		Files:   map[string]string{"//main.star": base64.StdEncoding.EncodeToString(compileToStarc(t, `x = 1`))},
		Stdlib:  map[string]string{},
	}
	data, err := starlarkrt.EncryptTBP(b, []byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatalf("EncryptTBP: %v", err)
	}
	path := filepath.Join(t.TempDir(), "enc.tbp")
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	err = runEntry(path, nil)
	if err == nil {
		t.Fatal("expected error for encrypted .tbp, got nil")
	}
	if !strings.Contains(err.Error(), "加密") {
		t.Errorf("error = %v, want mention 加密", err)
	}
}

// TestRunEntry_MissingFile_Errors 验证入口不存在 → 报错（不吞错）。
func TestRunEntry_MissingFile_Errors(t *testing.T) {
	langFlag = "en"
	if err := runEntry(filepath.Join(t.TempDir(), "nope.star"), nil); err == nil {
		t.Fatal("expected error for missing entry, got nil")
	}
}
