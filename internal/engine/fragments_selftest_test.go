package engine

import (
	"path/filepath"
	"testing"
)

// TestFragmentsSelftest 运行 samples/lib/tests/selftest.star，验证片段库采集运行
// 深模块（@lib:run/check_admin）——fixture env（临时 workdir + 假安装树，
// install_path 覆盖）断言 run 端到端（迷你产品 admin=False 注册产物）。
func TestFragmentsSelftest(t *testing.T) {
	root := findProjectRoot(t)
	script := filepath.Join(root, "samples", "lib", "tests", "selftest.star")
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	env.libRoot = filepath.Join(root, "starlark")
	if err := env.RunScript(script); err != nil {
		t.Fatalf("run fragments selftest: %v", err)
	}
}
