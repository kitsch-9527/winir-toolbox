package engine

import (
	"os"
	"path/filepath"
	"testing"
)

// TestTemplateSelftest 把 template/samples/action/example_av 临时 staging 成
// 一个带 .collectroot 的工程根（并把 //lib/system.star 一起拷贝），用真实引擎
// 跑模板自测。这样 template/ 不会脱离主仓漂移，也不需要把它永久放进 samples/。
//
// 运行时 system(ctx) 会命中真实 Windows 采集；CI 的 windows-latest 是提权会话，
// 与 template/README.md 的手动验收路径一致。
func TestTemplateSelftest(t *testing.T) {
	root := findProjectRoot(t)
	proj := t.TempDir()

	if err := os.WriteFile(filepath.Join(proj, ".collectroot"), nil, 0644); err != nil {
		t.Fatalf("write .collectroot: %v", err)
	}
	copyTree(t, filepath.Join(root, "template", "samples", "action", "example_av"),
		filepath.Join(proj, "action", "example_av"))
	if err := os.MkdirAll(filepath.Join(proj, "lib"), 0755); err != nil {
		t.Fatalf("mkdir lib: %v", err)
	}
	copyFile(t, filepath.Join(root, "samples", "lib", "system.star"),
		filepath.Join(proj, "lib", "system.star"))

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
	env.libRoot = filepath.Join(root, "starlark")

	entry := filepath.Join(proj, "action", "example_av", "tests", "selftest.star")
	if err := env.RunScript(entry); err != nil {
		t.Fatalf("run template selftest: %v", err)
	}

	sessions, err := filepath.Glob(filepath.Join(proj, "build", "example_av_selftest_*"))
	if err != nil {
		t.Fatalf("glob session: %v", err)
	}
	if len(sessions) == 0 {
		t.Fatal("template selftest produced no build/example_av_selftest_* session")
	}
	if _, err := os.Stat(filepath.Join(sessions[0], "report.json")); err != nil {
		t.Fatalf("template session missing report.json: %v", err)
	}
}

// copyTree 递归复制 src 到 dst（Go 1.20 没有 os.CopyFS）。
func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		return copyFileErr(p, target, info.Mode())
	})
	if err != nil {
		t.Fatalf("copy tree %s -> %s: %v", src, dst, err)
	}
}

func copyFile(t *testing.T, src, dst string) {
	t.Helper()
	info, err := os.Stat(src)
	if err != nil {
		t.Fatalf("stat %s: %v", src, err)
	}
	if err := copyFileErr(src, dst, info.Mode()); err != nil {
		t.Fatalf("copy %s -> %s: %v", src, dst, err)
	}
}

func copyFileErr(src, dst string, mode os.FileMode) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	return os.WriteFile(dst, data, mode)
}
