package engine

import (
	"os"
	"path/filepath"
	"testing"

	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

// TestExamplesCompile 受限谓词编译 examples/ 下所有 .star。
// 示例是用户从零复制的第一份代码，必须与 samples/ 同样的用户模块纪律：
// 不能裸调采集器 builtin。
func TestExamplesCompile(t *testing.T) {
	root := findProjectRoot(t)
	scripts := walkStarFiles(t, filepath.Join(root, "examples"))
	if len(scripts) == 0 {
		t.Fatal("no .star examples found")
	}
	restricted := func(name string) bool { return starlarkrt.PredeclaredNameSet()[name] }
	for _, script := range scripts {
		rel, err := filepath.Rel(root, script)
		if err != nil {
			t.Fatalf("rel %s: %v", script, err)
		}
		src, err := os.ReadFile(script)
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		if _, prog, err := starlark.SourceProgramOptions(new(syntax.FileOptions), rel, src, restricted); err != nil {
			t.Fatalf("%s compile failed: %v", rel, err)
		} else if prog == nil {
			t.Fatalf("%s: nil program", rel)
		}
	}
}

// TestExamplesRun 真跑 examples/ 的两个入口：
// - hello/main.star：纯 @std，不落证据；
// - system_info/main.star：@lib:run 产品，产 system_info.json + report.json。
func TestExamplesRun(t *testing.T) {
	root := findProjectRoot(t)
	libRoot := filepath.Join(root, "starlark")

	t.Run("hello", func(t *testing.T) {
		env, err := NewStarlarkEnv("en")
		if err != nil {
			t.Fatalf("NewStarlarkEnv: %v", err)
		}
		env.libRoot = libRoot
		if err := env.RunScript(filepath.Join(root, "examples", "hello", "main.star")); err != nil {
			t.Fatalf("run hello example: %v", err)
		}
	})

	t.Run("system_info", func(t *testing.T) {
		proj := t.TempDir()
		orig, err := os.Getwd()
		if err != nil {
			t.Fatalf("getwd: %v", err)
		}
		if err := os.Chdir(proj); err != nil {
			t.Fatalf("chdir %s: %v", proj, err)
		}
		t.Cleanup(func() {
			if err := os.Chdir(orig); err != nil {
				t.Errorf("restore cwd %q: %v", orig, err)
			}
		})

		env, err := NewStarlarkEnv("en")
		if err != nil {
			t.Fatalf("NewStarlarkEnv: %v", err)
		}
		env.libRoot = libRoot
		if err := env.RunScript(filepath.Join(root, "examples", "system_info", "main.star")); err != nil {
			t.Fatalf("run system_info example: %v", err)
		}

		sessions, err := filepath.Glob(filepath.Join(proj, "build", "SystemInfoExample_*"))
		if err != nil {
			t.Fatalf("glob session: %v", err)
		}
		var sessionDir string
		for _, p := range sessions {
			if info, err := os.Stat(p); err == nil && info.IsDir() {
				sessionDir = p
				break
			}
		}
		if sessionDir == "" {
			t.Fatal("system_info example produced no build/SystemInfoExample_* session directory")
		}
		for _, name := range []string{"system_info.json", "report.json"} {
			if _, err := os.Stat(filepath.Join(sessionDir, name)); err != nil {
				t.Fatalf("session missing %s: %v", name, err)
			}
		}
	})
}
