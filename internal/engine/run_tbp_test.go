package engine

import (
	"encoding/base64"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
)

func TestRunTBP_ExecutesBundle(t *testing.T) {
	helper := compileToStarc(t, `def h():
    return 42`)
	entry := compileToStarc(t, `load("//helper.star", "h")
result = h()`)
	b := &Bundle{
		Version: 2,
		Entry:   "//main.star",
		Files: map[string]string{
			"//main.star":   base64.StdEncoding.EncodeToString(entry),
			"//helper.star": base64.StdEncoding.EncodeToString(helper),
		},
		Stdlib: map[string]string{},
	}

	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	if err := env.RunTBP(b); err != nil {
		t.Fatalf("RunTBP failed: %v", err)
	}
	v, ok := env.globals["result"]
	if !ok || v.String() != "42" {
		t.Errorf("result = %v, want 42", v)
	}
}

func TestRunTBP_EntryRestrictedPredeclared(t *testing.T) {
	// 漏洞修复：入口裸调 out_csv（full-only builtin）→ 报错
	entry := compileToStarc(t, `x = out_csv`)
	b := &Bundle{
		Version: 2,
		Entry:   "//main.star",
		Files:   map[string]string{"//main.star": base64.StdEncoding.EncodeToString(entry)},
		Stdlib:  map[string]string{},
	}
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	if err := env.RunTBP(b); err == nil {
		t.Fatal("expected error (entry must not see full predeclared), got nil")
	}
}

func TestRunTBP_StdlibFullPredeclared(t *testing.T) {
	// 标准库模块能调 full-only builtin；入口经 @std 引用它
	mod := compileToStarc(t, `val = out_csv`)
	entry := compileToStarc(t, `load("@std:mymod", "val")
result = val`)
	b := &Bundle{
		Version: 2,
		Entry:   "//main.star",
		Files:   map[string]string{"//main.star": base64.StdEncoding.EncodeToString(entry)},
		Stdlib:  map[string]string{"@std//lib/mymod.star": base64.StdEncoding.EncodeToString(mod)},
	}
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	if err := env.RunTBP(b); err != nil {
		t.Fatalf("RunTBP failed: %v", err)
	}
	if v := env.globals["result"]; v == nil {
		t.Error("global 'result' not set")
	}
}

// TestRunTBPFile_ExecutesFile 验证 RunTBPFile 读取明文 .tbp 文件并执行入口
// （toolbox-run 的 run 命令与 auto-mode 的剧本加载共用 seam）。
func TestRunTBPFile_ExecutesFile(t *testing.T) {
	entry := compileToStarc(t, `result = 7`)
	b := &Bundle{
		Version: 2,
		Entry:   "//main.star",
		Role:    string(starlarkrt.RoleRun), // 纯 run 脚本 bundle；Role 空会在 SetRun 下保守拦截
		Files:   map[string]string{"//main.star": base64.StdEncoding.EncodeToString(entry)},
		Stdlib:  map[string]string{},
	}
	data, err := starlarkrt.EncodeTBP(b)
	if err != nil {
		t.Fatalf("EncodeTBP: %v", err)
	}
	path := filepath.Join(t.TempDir(), "playbook.tbp")
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatalf("write: %v", err)
	}

	env, err := NewRunEnv("en")
	if err != nil {
		t.Fatalf("NewRunEnv: %v", err)
	}
	if err := env.RunTBPFile(path); err != nil {
		t.Fatalf("RunTBPFile: %v", err)
	}
	if v := env.Globals()["result"]; v == nil || v.String() != "7" {
		t.Errorf("result = %v, want 7", v)
	}
}

// TestRunTBPFile_EncryptedErrors 验证加密 .tbp → RunTBPFile 报错
// （无 --key；解密属 engage 域，run 剥离 manifest/report/enrich）。
func TestRunTBPFile_EncryptedErrors(t *testing.T) {
	b := &Bundle{
		Version: 2,
		Entry:   "//main.star",
		Files:   map[string]string{"//main.star": base64.StdEncoding.EncodeToString(compileToStarc(t, `result = 1`))},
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

	env, err := NewRunEnv("en")
	if err != nil {
		t.Fatalf("NewRunEnv: %v", err)
	}
	err = env.RunTBPFile(path)
	if err == nil {
		t.Fatal("expected error for encrypted .tbp, got nil")
	}
	if !strings.Contains(err.Error(), "加密") {
		t.Errorf("error = %v, want mention 加密", err)
	}
}

// TestRunTBPFile_MissingFileErrors 验证文件不存在 → 报错（不吞错）。
func TestRunTBPFile_MissingFileErrors(t *testing.T) {
	env, err := NewRunEnv("en")
	if err != nil {
		t.Fatalf("NewRunEnv: %v", err)
	}
	err = env.RunTBPFile(filepath.Join(t.TempDir(), "nope.tbp"))
	if err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

// buildTBP 构造一个可执行的 v2 Bundle（入口 result = 1）。
func buildTBP(t *testing.T) *Bundle {
	t.Helper()
	return &Bundle{
		Version: 2,
		Entry:   "//main.star",
		Files: map[string]string{
			"//main.star": base64.StdEncoding.EncodeToString(compileToStarc(t, `result = 1`)),
		},
		Stdlib: map[string]string{},
	}
}

// writeTBP 把 .tbp 字节写入临时目录，返回路径。
func writeTBP(t *testing.T, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "playbook.tbp")
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	return path
}

// TestOpenTBP_Plaintext 验证明文 .tbp + 空 key → 直接返回 Bundle（Entry 正确）。
func TestOpenTBP_Plaintext(t *testing.T) {
	data, err := starlarkrt.EncodeTBP(buildTBP(t))
	if err != nil {
		t.Fatalf("EncodeTBP: %v", err)
	}
	path := writeTBP(t, data)

	bundle, err := OpenTBP(path, "")
	if err != nil {
		t.Fatalf("OpenTBP: %v", err)
	}
	if bundle == nil {
		t.Fatal("bundle is nil, want non-nil")
	}
	if bundle.Entry != "//main.star" {
		t.Errorf("Entry = %q, want //main.star", bundle.Entry)
	}
}

// TestOpenTBP_PlaintextIgnoresKey 验证明文容器传非法 --key → 仍成功
// （证明明文分支在触碰 keyHex 之前就返回，不解析 key）。
func TestOpenTBP_PlaintextIgnoresKey(t *testing.T) {
	data, err := starlarkrt.EncodeTBP(buildTBP(t))
	if err != nil {
		t.Fatalf("EncodeTBP: %v", err)
	}
	path := writeTBP(t, data)

	bundle, err := OpenTBP(path, "zz")
	if err != nil {
		t.Fatalf("OpenTBP: %v (plaintext must ignore key)", err)
	}
	if bundle == nil {
		t.Fatal("bundle is nil, want non-nil")
	}
}

// TestOpenTBP_EncryptedWithKey 验证加密 .tbp + 正确 key → 解密成功返回 Bundle。
func TestOpenTBP_EncryptedWithKey(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	data, err := starlarkrt.EncryptTBP(buildTBP(t), key)
	if err != nil {
		t.Fatalf("EncryptTBP: %v", err)
	}
	path := writeTBP(t, data)

	bundle, err := OpenTBP(path, hex.EncodeToString(key))
	if err != nil {
		t.Fatalf("OpenTBP: %v", err)
	}
	if bundle == nil {
		t.Fatal("bundle is nil, want non-nil")
	}
}

// TestOpenTBP_EncryptedEmptyKey 验证加密 .tbp + 空 key → 报错且含「加密」。
func TestOpenTBP_EncryptedEmptyKey(t *testing.T) {
	data, err := starlarkrt.EncryptTBP(buildTBP(t), []byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatalf("EncryptTBP: %v", err)
	}
	path := writeTBP(t, data)

	_, err = OpenTBP(path, "")
	if err == nil {
		t.Fatal("expected error for encrypted .tbp with empty key, got nil")
	}
	if !strings.Contains(err.Error(), "加密") {
		t.Errorf("error = %v, want mention 加密", err)
	}
}

// TestOpenTBP_KeyWrongLength 验证加密 + 非 32 字节 key → 报错含长度校验消息。
func TestOpenTBP_KeyWrongLength(t *testing.T) {
	data, err := starlarkrt.EncryptTBP(buildTBP(t), []byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatalf("EncryptTBP: %v", err)
	}
	path := writeTBP(t, data)

	_, err = OpenTBP(path, "abcd") // 2 字节
	if err == nil {
		t.Fatal("expected error for wrong-length key, got nil")
	}
	if !strings.Contains(err.Error(), "--key 必须是 32 字节") {
		t.Errorf("error = %v, want mention --key 必须是 32 字节", err)
	}
}

// TestOpenTBP_KeyInvalidHex 验证加密 + 非法 hex key → 报错含解码消息。
func TestOpenTBP_KeyInvalidHex(t *testing.T) {
	data, err := starlarkrt.EncryptTBP(buildTBP(t), []byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatalf("EncryptTBP: %v", err)
	}
	path := writeTBP(t, data)

	_, err = OpenTBP(path, "zz")
	if err == nil {
		t.Fatal("expected error for invalid hex key, got nil")
	}
	if !strings.Contains(err.Error(), "解码 --key") {
		t.Errorf("error = %v, want mention 解码 --key", err)
	}
}

// TestOpenTBP_MissingFile 验证文件不存在 → 报错（不吞错）。
func TestOpenTBP_MissingFile(t *testing.T) {
	_, err := OpenTBP(filepath.Join(t.TempDir(), "nope.tbp"), "")
	if err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

func TestRunTBP_StdlibVersionMismatch(t *testing.T) {
	// 版本契约：标准库引用引擎没有的 builtin → 自然失败 + 可操作提示
	mod := compileToStarc(t, `x = nonexistent_builtin()`)
	entry := compileToStarc(t, `load("@std:mymod", "x")
result = x`)
	b := &Bundle{
		Version: 2,
		Entry:   "//main.star",
		Files:   map[string]string{"//main.star": base64.StdEncoding.EncodeToString(entry)},
		Stdlib:  map[string]string{"@std//lib/mymod.star": base64.StdEncoding.EncodeToString(mod)},
	}
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	err = env.RunTBP(b)
	if err == nil {
		t.Fatal("expected error for missing builtin, got nil")
	}
	if !strings.Contains(err.Error(), "重新打包") {
		t.Errorf("error = %v, want actionable hint mentioning 重新打包", err)
	}
}
