package engine

import (
	"path/filepath"
	"testing"
)

// TestTestFileInjection 验证 runEntry 注入 __test_file__（规范标签 + 工程根）。
// 入口脚本与 @std 模块都应可见（快照机制在 module 层读它）。
func TestTestFileInjection(t *testing.T) {
	root := findProjectRoot(t)
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	env.libRoot = filepath.Join(root, "starlark")
	env.testFileLabel = "starlark/tests/x.star"
	env.testProjectRoot = root

	script := `
load("@std:log", "log")
log.assert(__test_file__.file == "starlark/tests/x.star", {"zh": "bad file", "en": "bad file"})
log.assert(type(__test_file__.root) == "string" and len(__test_file__.root) > 0, {"zh": "bad root", "en": "bad root"})
`
	if err := runSource(env, "starlark/tests/x.star", []byte(script)); err != nil {
		t.Fatalf("injected script failed: %v", err)
	}
}
