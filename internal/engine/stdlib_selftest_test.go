package engine

import (
	"os"
	"path/filepath"
	"testing"
)

// TestStdlibSelfTest 运行 starlark/tests/*.star 标准库原生测试。
//
// 每个脚本用 Starlark 原生语法 load(@std:...) 并 log.assert 断言（不写 Go 测试）。
// 断言失败经 fail 冒泡为执行错误，Go 测试随之失败——同一套 .star 脚本也可手动
// 经 `toolbox-engage collect starlark/tests/<name>.star` 运行。
func TestStdlibSelfTest(t *testing.T) {
	root := findProjectRoot(t)
	testsDir := filepath.Join(root, "starlark", "tests")
	scripts, err := filepath.Glob(filepath.Join(testsDir, "*.star"))
	if err != nil {
		t.Fatalf("glob stdlib tests: %v", err)
	}
	if len(scripts) == 0 {
		t.Fatalf("no stdlib test scripts in %s", testsDir)
	}

	libRoot := filepath.Join(root, "starlark")
	for _, script := range scripts {
		name := filepath.Base(script)
		if name == "logfile.star" {
			// 由 TestLogfileSelfTest 覆盖（该测试负责 _logfile_selftest/ 清理）。
			// 此处不重跑，否则会重新创建该目录且不复用其 defer 清理，污染源树。
			continue
		}
		if name == "run_all.star" {
			// 包级聚合测试入口（官方库 ）：跨模块 load 兄弟测试文件，需 .tbp 容器
			// 自包含环境（compile-star --pack → collect <包>_tests.tbp）。单文件模式
			// 的 in-memory provider 只有当前文件，load //starlark/tests/*.star 找不到——
			// 此径由打包验证覆盖（scripts/xp-integration-test 或手动 collect .tbp）。
			continue
		}
		t.Run(name, func(t *testing.T) {
			env, err := NewStarlarkEnv("en")
			if err != nil {
				t.Fatalf("NewStarlarkEnv: %v", err)
			}
			env.libRoot = libRoot
			env.testFileLabel = "starlark/tests/" + name
			env.testProjectRoot = root

			data, err := os.ReadFile(script)
			if err != nil {
				t.Fatalf("read %s: %v", name, err)
			}
			if err := runSource(env, "starlark/tests/"+name, data); err != nil {
				t.Fatalf("%s 执行失败: %v", name, err)
			}
		})
	}
}
