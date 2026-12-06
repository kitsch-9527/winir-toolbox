package engine

import (
	"os"
	"path/filepath"
	"testing"
)

// TestRunner_TestContextInjected 验证 RunRequest.TestContext 经 Runner.Run →
// runEntry 注入 __test_file__（入口与 @std 模块都可见）。
func TestRunner_TestContextInjected(t *testing.T) {
	root := findProjectRoot(t)
	proj := t.TempDir()
	if err := os.WriteFile(filepath.Join(proj, ".collectroot"), nil, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(proj, "tests"), 0755); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(proj, "tests", "x.star")
	if err := os.WriteFile(script, []byte(`
load("@std:log", "log")
log.assert(__test_file__.file == "tests/x.star", {"zh": "bad file", "en": "bad file"})
log.assert(len(__test_file__.root) > 0, {"zh": "bad root", "en": "bad root"})
`), 0644); err != nil {
		t.Fatal(err)
	}

	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	env.libRoot = filepath.Join(root, "starlark")

	req := RunRequest{
		EntryPath:   script,
		TestContext: &RunTestContext{File: "tests/x.star"},
	}
	if _, err := NewRunner().Run(env, req); err != nil {
		t.Fatalf("Runner.Run with TestContext: %v", err)
	}
}
