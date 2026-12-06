package engine

import (
	"path/filepath"
	"testing"
)

// TestInfoSystemSelftest 运行 samples/lib/tests/system_selftest.star，验证 system 片段的
// is_old XP 检测 + 跨目录 load("//lib/system.star") 经工程根解析。
func TestInfoSystemSelftest(t *testing.T) {
	root := findProjectRoot(t)
	script := filepath.Join(root, "samples", "lib", "tests", "system_selftest.star")
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	env.libRoot = filepath.Join(root, "starlark")
	if err := env.RunScript(script); err != nil {
		t.Fatalf("run info selftest: %v", err)
	}
}
