package engine

import (
	"path/filepath"
	"testing"
)

// newTestEnv 构造指向仓库 starlark/ 磁盘标准库的 StarlarkEnv（共享测试基建）。
func newTestEnv(t *testing.T) *StarlarkEnv {
	t.Helper()
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	return env
}

// TestRunEntry_Source_LoadsStdlib 验证 runSource 经真实 loader seam 执行内存源码：
// 入口 load("@std:reg") 走磁盘标准库 provider，globals 并入 env.globals。
func TestRunEntry_Source_LoadsStdlib(t *testing.T) {
	env := newTestEnv(t)
	if err := runSource(env, "main.star", []byte(`load("@std:reg", "reg")
result = type(reg)`)); err != nil {
		t.Fatalf("runSource: %v", err)
	}
	if v := env.globals["result"]; v == nil || v.String() != `"struct"` {
		t.Errorf("result = %v, want \"struct\"", v)
	}
}

// TestRunEntry_Source_RestrictedPredeclared 验证入口经 runEntry 只拿受限 predeclared：
// 裸调 out_csv（full-only builtin）→ 编译错误。
func TestRunEntry_Source_RestrictedPredeclared(t *testing.T) {
	env := newTestEnv(t)
	if err := runSource(env, "main.star", []byte(`x = out_csv`)); err == nil {
		t.Fatal("expected error for bare action builtin in entry, got nil")
	}
}
