package engine

import (
	"os"
	"path/filepath"
	"testing"

	"go.starlark.net/starlark"
)

// callBuiltin 通过 predeclared builtin 的公开接口调用 action builtin。
func callBuiltin(t *testing.T, env *StarlarkEnv, name string, args ...starlark.Value) starlark.Value {
	t.Helper()
	v, err := callBuiltinResult(t, env, name, args...)
	if err != nil {
		t.Fatalf("call %q: %v", name, err)
	}
	return v
}

// callBuiltinResult 调用 action builtin 并返回 (值, 错误)。
func callBuiltinResult(t *testing.T, env *StarlarkEnv, name string, args ...starlark.Value) (starlark.Value, error) {
	t.Helper()
	b, ok := env.predeclared[name]
	if !ok {
		t.Fatalf("builtin %q not registered", name)
	}
	return starlark.Call(env.thread, b, starlark.Tuple(args), nil)
}

// ── exe_dir ───────────────────────────────────────────────────────────────────

// TestExeDirBuiltin 验证 exe_dir 返回 os.Executable() 所在目录（exe 同级）。
func TestExeDirBuiltin(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}

	v := callBuiltin(t, env, "exe_dir")
	dir, ok := v.(starlark.String)
	if !ok {
		t.Fatalf("exe_dir 应返回 string, got %s", v.Type())
	}
	if string(dir) == "" {
		t.Fatal("exe_dir 不应为空")
	}

	// 行为断言：等于 os.Executable() 所在目录，且该目录存在
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	want := filepath.Dir(exe)
	if string(dir) != want {
		t.Fatalf("exe_dir = %q, want %q", string(dir), want)
	}
	st, err := os.Stat(string(dir))
	if err != nil || !st.IsDir() {
		t.Fatalf("exe_dir 应指向存在的目录: %v", err)
	}
}

// callBuiltinKwargs 调用 action builtin 并传入 kwargs（callBuiltin 仅支持位置参）。
func callBuiltinKwargs(t *testing.T, env *StarlarkEnv, name string, args []starlark.Value, kwargs []starlark.Tuple) (starlark.Value, error) {
	t.Helper()
	b, ok := env.predeclared[name]
	if !ok {
		t.Fatalf("builtin %q not registered", name)
	}
	return starlark.Call(env.thread, b, starlark.Tuple(args), kwargs)
}

// ── fs_move ───────────────────────────────────────────────────────────────────

// TestFSMoveBuiltin 验证 fs_move 移动文件：源消失、目标存在且内容一致。
func TestFSMoveBuiltin(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	base := t.TempDir()
	src := filepath.Join(base, "src.txt")
	// 目标父目录 sub 不存在——验证自动创建
	dest := filepath.Join(base, "sub", "dst.txt")
	if err := os.WriteFile(src, []byte("data"), 0644); err != nil {
		t.Fatalf("write src: %v", err)
	}

	callBuiltin(t, env, "fs_move", starlark.String(src), starlark.String(dest))

	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Fatalf("移动后源 %s 应不存在", src)
	}
	data, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("目标 %s 应存在: %v", dest, err)
	}
	if string(data) != "data" {
		t.Fatalf("目标内容 = %q, want %q", string(data), "data")
	}
}

// ── fs_remove ─────────────────────────────────────────────────────────────────

// TestFSRemoveBuiltin 验证 fs_remove 删除单文件与整棵目录树。
func TestFSRemoveBuiltin(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	base := t.TempDir()

	// 单文件
	f := filepath.Join(base, "f.txt")
	if err := os.WriteFile(f, []byte("x"), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	callBuiltin(t, env, "fs_remove", starlark.String(f))
	if _, err := os.Stat(f); !os.IsNotExist(err) {
		t.Fatalf("文件 %s 应已删除", f)
	}

	// 目录树
	dir := filepath.Join(base, "tree")
	if err := os.MkdirAll(filepath.Join(dir, "a", "b"), 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a", "b", "x.txt"), []byte("x"), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	callBuiltin(t, env, "fs_remove", starlark.String(dir))
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("目录树 %s 应已删除", dir)
	}
}

// ── windows_trace ─────────────────────────────────────────────────────────────

// TestWindowsTraceRegistered 验证 windows_trace 已注册（可调用）。
func TestWindowsTraceRegistered(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	if _, ok := env.predeclared["windows_trace"]; !ok {
		t.Fatal("windows_trace 未注册")
	}
}

// TestWindowsTraceBadOutput 验证空 output 优雅报错（不 panic、不建会话）。
func TestWindowsTraceBadOutput(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	if _, err := callBuiltinResult(t, env, "windows_trace", starlark.String("")); err == nil {
		t.Fatal("空 output 应返回错误")
	}
}
