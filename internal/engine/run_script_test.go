package engine

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

func TestRunScript_LoadsStdlib(t *testing.T) {
	proj := t.TempDir()
	if err := os.WriteFile(filepath.Join(proj, "main.star"), []byte(`load("@std:reg", "reg")
result = type(reg)`), 0644); err != nil {
		t.Fatal(err)
	}
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")

	if err := env.RunScript(filepath.Join(proj, "main.star")); err != nil {
		t.Fatalf("RunScript failed: %v", err)
	}
	if v := env.globals["result"]; v == nil || v.String() != `"struct"` {
		t.Errorf("result = %v, want \"struct\"", v)
	}
}

func TestRunScript_EntryRestrictedPredeclared(t *testing.T) {
	proj := t.TempDir()
	if err := os.WriteFile(filepath.Join(proj, "main.star"), []byte(`x = out_csv`), 0644); err != nil {
		t.Fatal(err)
	}
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")

	if err := env.RunScript(filepath.Join(proj, "main.star")); err == nil {
		t.Fatal("expected error for bare action builtin in entry, got nil")
	}
}

func TestRunScript_CrossDirLoadViaProjectRoot(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, starlarkrt.ProjectRootMarker), []byte(""), 0644); err != nil {
		t.Fatal(err)
	}
	apps := filepath.Join(root, "apps")
	lib := filepath.Join(root, "lib")
	if err := os.MkdirAll(apps, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(lib, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(apps, "main.star"),
		[]byte("load(\"//lib/helper.star\", \"h\")\nresult = h()"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lib, "helper.star"),
		[]byte("def h():\n    return 42"), 0644); err != nil {
		t.Fatal(err)
	}

	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	env.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	if err := env.RunScript(filepath.Join(apps, "main.star")); err != nil {
		t.Fatalf("RunScript cross-dir load failed: %v", err)
	}
	if v := env.globals["result"]; v == nil || v.String() != "42" {
		t.Errorf("result = %v, want 42", v)
	}
}

func TestRunScript_StarcEntryKeepsEntryDirRoot(t *testing.T) {
	// .starc 单模块字节码入口锚定自身目录（不做工程根上溯）：跨目录 //lib/helper.star
	// 不应解析成功（编译型 playbook 不支持跨目录工程加载，用源码 .star 或 .tbp）；
	// 源码 .star 入口仍经 FindProjectRoot 锚定标记根，跨目录加载成功。
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, starlarkrt.ProjectRootMarker), []byte(""), 0644); err != nil {
		t.Fatal(err)
	}
	apps := filepath.Join(root, "apps")
	lib := filepath.Join(root, "lib")
	if err := os.MkdirAll(apps, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(lib, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(apps, "main.star"),
		[]byte("load(\"//lib/helper.star\", \"h\")\nresult = h()"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lib, "helper.star"),
		[]byte("def h():\n    return 42"), 0644); err != nil {
		t.Fatal(err)
	}

	// 与 pack.go compileModule 同 API：SourceProgramOptions + Program.Write 编译 .starc
	compile := func(name string, src []byte) []byte {
		_, prog, err := starlark.SourceProgramOptions(
			new(syntax.FileOptions), name, src, func(string) bool { return false },
		)
		if err != nil {
			t.Fatalf("compile %s: %v", name, err)
		}
		var buf bytes.Buffer
		if err := prog.Write(&buf); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
		return buf.Bytes()
	}
	mainSrc, err := os.ReadFile(filepath.Join(apps, "main.star"))
	if err != nil {
		t.Fatal(err)
	}
	helperSrc, err := os.ReadFile(filepath.Join(lib, "helper.star"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(apps, "main.starc"), compile("main.star", mainSrc), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lib, "helper.starc"), compile("helper.star", helperSrc), 0644); err != nil {
		t.Fatal(err)
	}

	// 负控制：.starc 入口锚定自身目录，跨目录 //lib/helper.star 加载必须失败
	envStarc, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	envStarc.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	if err := envStarc.RunScript(filepath.Join(apps, "main.starc")); err == nil {
		t.Fatal("expected RunScript(.starc) to fail loading //lib/helper.star, got nil")
	}

	// 正控制：源码 .star 入口仍锚定标记根，跨目录加载成功 result = 42
	envStar, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	envStar.libRoot = filepath.Join(findProjectRoot(t), "starlark")
	if err := envStar.RunScript(filepath.Join(apps, "main.star")); err != nil {
		t.Fatalf("RunScript(.star) cross-dir load failed: %v", err)
	}
	if v := envStar.globals["result"]; v == nil || v.String() != "42" {
		t.Errorf("result = %v, want 42", v)
	}
}
