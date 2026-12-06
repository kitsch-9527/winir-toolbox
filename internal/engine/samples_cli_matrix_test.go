package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kitsch-9527/winir-toolbox/internal/stdio"
)

// ── ：samples/action/cli 16 域端到端矩阵（发现即修复项的 TDD 回归）────────
//
// 这些测试编码 验证矩阵中「就地修复」的命令形态（任务 focus），
// 保证 matrix 里声明的调用形态不被后续改动破坏：
// - fs find <root> <pattern> —— pattern 是位置参数（文档契约 toolbox fs find <root> <pattern>）
// - ps find <keyword> —— 按名称模糊匹配（文档契约：按名称模糊查找进程）
// - util zip pack / json read / windows path / file info / file hash / file signature
// —— util 域子命令形态（矩阵声明的调用）
// - version —— root 级 version 命令（REPL 喂 version 的交互入口）

// runSamplesCLI 经真实 loader seam 运行 samples/action/cli/main.star，捕获 stdout，返回 (输出, err)。
// stdout 捕获：out.table / cli.execute 都写 os.Stdout（stdio.EncodingWriter），
// 测试期间用管道替换 os.Stdout 收集。
func runSamplesCLI(t *testing.T, argv ...string) (string, error) {
	t.Helper()
	saved := stdio.Encoding
	defer stdio.SetEncoding(saved)
	root := findProjectRoot(t)
	env := newTestEnv(t)

	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stdout = w
	runErr := env.runEntry(NewDiskProvider(env.libRoot), NewDiskProvider(env.libRoot), NewDiskProvider(filepath.Join(root, "samples")),
		"//action/cli/main.star", argv)
	_ = w.Close()
	os.Stdout = old

	var sb strings.Builder
	buf := make([]byte, 8192)
	for {
		n, rerr := r.Read(buf)
		sb.Write(buf[:n])
		if rerr != nil {
			break
		}
	}
	return sb.String(), runErr
}

// TestSamplesCLI_Matrix_FsFindPositional 验证 fs find 的 pattern 是位置参数
// （filesystem_find 的 root/pattern 双必填契约；文档 toolbox fs find <root> <pattern>）。
func TestSamplesCLI_Matrix_FsFindPositional(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.log"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	out, err := runSamplesCLI(t, "fs", "find", dir, "*.log")
	if err != nil {
		t.Fatalf("fs find（pattern 位置参数）: %v", err)
	}
	if !strings.Contains(out, "a.log") {
		t.Errorf("fs find 输出应含 a.log，实际: %q", out)
	}
}

// TestSamplesCLI_Matrix_PsFindFuzzy 验证 ps find 按名称模糊匹配（子串命中）：
// 用当前测试进程名的子串去查，必须命中（文档契约：按名称模糊查找进程）。
func TestSamplesCLI_Matrix_PsFindFuzzy(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Base(exe)                          // 如 engine.test.exe
	sub := strings.TrimSuffix(base, filepath.Ext(base)) // 如 engine.test
	if len(sub) < 4 {
		t.Fatalf("测试进程名过短: %q", sub)
	}
	term := sub[:len(sub)/2+1] // 只取前缀子串，证明"模糊"而非"精确"
	out, err := runSamplesCLI(t, "ps", "find", term)
	if err != nil {
		t.Fatalf("ps find %q: %v", term, err)
	}
	if strings.TrimSpace(out) == "" {
		t.Errorf("ps find %q 空输出：期望按子串 %q 命中测试进程 %q", term, term, sub)
	}
}

// TestSamplesCLI_Matrix_UtilSubcommands 验证 util 域的子命令形态
// （zip pack / json read / windows path / file info / file hash / file signature）。
func TestSamplesCLI_Matrix_UtilSubcommands(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "x.txt"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	zipDst := filepath.Join(t.TempDir(), "out.zip")
	jsonPath := filepath.Join(t.TempDir(), "data.json")
	if err := os.WriteFile(jsonPath, []byte(`{"a":1}`), 0644); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		argv []string
	}{
		{"zip pack", []string{"util", "zip", "pack", dir, zipDst}},
		{"json read", []string{"util", "json", "read", jsonPath}},
		{"windows path", []string{"util", "windows", "path", "Desktop"}},
		{"file info", []string{"util", "file", "info", jsonPath}},
		{"file hash", []string{"util", "file", "hash", jsonPath}},
		{"file signature", []string{"util", "file", "signature", exe}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := runSamplesCLI(t, c.argv...); err != nil {
				t.Fatalf("%s: %v", c.name, err)
			}
		})
	}
	if _, err := os.Stat(zipDst); err != nil {
		t.Errorf("zip pack 应生成 %s: %v", zipDst, err)
	}
}

// TestSamplesCLI_Matrix_RootVersion 验证 root 级 version 命令
// （REPL 空 argv 喂 version 的交互入口；对齐原 toolbox 的 root version）。
func TestSamplesCLI_Matrix_RootVersion(t *testing.T) {
	out, err := runSamplesCLI(t, "version")
	if err != nil {
		t.Fatalf("root version: %v", err)
	}
	if !strings.Contains(out, "version") {
		t.Errorf("root version 输出应含 version 键，实际: %q", out)
	}
}
