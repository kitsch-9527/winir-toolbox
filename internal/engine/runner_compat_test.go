package engine

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

func TestRunScript_RunsStarEntry(t *testing.T) {
	proj := t.TempDir()
	entry := filepath.Join(proj, "main.star")
	if err := os.WriteFile(entry, []byte(`result = 42`), 0644); err != nil {
		t.Fatalf("WriteFile(main.star): %v", err)
	}

	env := newTestEnv(t)
	if err := env.RunScript(entry); err != nil {
		t.Fatalf("RunScript(.star): %v", err)
	}
	if v := env.Globals()["result"]; v == nil || v.String() != "42" {
		t.Fatalf("result = %v, want 42", v)
	}
}

func TestRunScript_RunsStarcEntry(t *testing.T) {
	proj := t.TempDir()
	entry := filepath.Join(proj, "main.starc")
	if err := os.WriteFile(entry, compileToStarc(t, `result = 42`), 0644); err != nil {
		t.Fatalf("WriteFile(main.starc): %v", err)
	}

	env := newTestEnv(t)
	if err := env.RunScript(entry); err != nil {
		t.Fatalf("RunScript(.starc): %v", err)
	}
	if v := env.Globals()["result"]; v == nil || v.String() != "42" {
		t.Fatalf("result = %v, want 42", v)
	}
}

func TestRunAny_DispatchesStarToScriptPath(t *testing.T) {
	proj := t.TempDir()
	entry := filepath.Join(proj, "main.star")
	if err := os.WriteFile(entry, []byte(`result = 7`), 0644); err != nil {
		t.Fatalf("WriteFile(main.star): %v", err)
	}

	env := newTestEnv(t)
	if err := env.RunAny(entry, nil, ""); err != nil {
		t.Fatalf("RunAny(.star): %v", err)
	}
	if v := env.Globals()["result"]; v == nil || v.String() != "7" {
		t.Fatalf("result = %v, want 7", v)
	}
}

func TestRunAny_DispatchesTbpToBundlePath(t *testing.T) {
	path := writeCompatTBP(t, `result = 9`)

	env, err := NewRunEnv("en")
	if err != nil {
		t.Fatalf("NewRunEnv: %v", err)
	}
	if err := env.RunAny(path, nil, ""); err != nil {
		t.Fatalf("RunAny(.tbp): %v", err)
	}
	if v := env.Globals()["result"]; v == nil || v.String() != "9" {
		t.Fatalf("result = %v, want 9", v)
	}
}

func TestRunTBPFile_RunsBundleFromPath(t *testing.T) {
	path := writeCompatTBP(t, `result = 11`)

	env, err := NewRunEnv("en")
	if err != nil {
		t.Fatalf("NewRunEnv: %v", err)
	}
	if err := env.RunTBPFile(path); err != nil {
		t.Fatalf("RunTBPFile: %v", err)
	}
	if v := env.Globals()["result"]; v == nil || v.String() != "11" {
		t.Fatalf("result = %v, want 11", v)
	}
}

func TestRunAny_MatchesRunnerRun_ForScript(t *testing.T) {
	proj := t.TempDir()
	entry := filepath.Join(proj, "main.star")
	if err := os.WriteFile(entry, []byte(`result = 13`), 0644); err != nil {
		t.Fatalf("WriteFile(main.star): %v", err)
	}

	legacyEnv := newTestEnv(t)
	if err := legacyEnv.RunAny(entry, nil, ""); err != nil {
		t.Fatalf("RunAny(.star): %v", err)
	}

	runnerEnv := newTestEnv(t)
	result, err := NewRunner().Run(runnerEnv, RunRequest{EntryPath: entry})
	if err != nil {
		t.Fatalf("Runner.Run(.star): %v", err)
	}
	if got, want := legacyEnv.Globals()["result"].String(), result.Globals["result"].String(); got != want {
		t.Fatalf("result mismatch: RunAny=%s Runner=%s", got, want)
	}
}

func TestRunAny_MatchesRunnerRun_ForTBP(t *testing.T) {
	path := writeCompatTBP(t, `result = 15`)

	legacyEnv, err := NewRunEnv("en")
	if err != nil {
		t.Fatalf("NewRunEnv: %v", err)
	}
	if err := legacyEnv.RunAny(path, nil, ""); err != nil {
		t.Fatalf("RunAny(.tbp): %v", err)
	}

	runnerEnv, err := NewRunEnv("en")
	if err != nil {
		t.Fatalf("NewRunEnv: %v", err)
	}
	result, err := NewRunner().Run(runnerEnv, RunRequest{EntryPath: path})
	if err != nil {
		t.Fatalf("Runner.Run(.tbp): %v", err)
	}
	if got, want := legacyEnv.Globals()["result"].String(), result.Globals["result"].String(); got != want {
		t.Fatalf("result mismatch: RunAny=%s Runner=%s", got, want)
	}
}

func TestRunTBP_MatchesRunnerRun(t *testing.T) {
	// RunTBP(bundle) 与 Runner.Run(path) 必须给出一致结果 —— 证明旧壳委托同一执行链。
	data, err := starlarkrt.EncodeTBP(buildTBP(t))
	if err != nil {
		t.Fatalf("EncodeTBP: %v", err)
	}
	path := writeTBP(t, data)

	bundle, err := OpenTBP(path, "")
	if err != nil {
		t.Fatalf("OpenTBP: %v", err)
	}

	legacyEnv := newTestEnv(t)
	if err := legacyEnv.RunTBP(bundle); err != nil {
		t.Fatalf("RunTBP: %v", err)
	}

	runnerEnv := newTestEnv(t)
	result, err := NewRunner().Run(runnerEnv, RunRequest{EntryPath: path})
	if err != nil {
		t.Fatalf("Runner.Run(.tbp): %v", err)
	}

	if got, want := legacyEnv.Globals()["result"].String(), result.Globals["result"].String(); got != want {
		t.Fatalf("result mismatch: RunTBP=%s Runner=%s", got, want)
	}
}

func TestRunTBPFile_MatchesRunnerRun(t *testing.T) {
	// RunTBPFile(path) 与 Runner.Run(path) 走同一 planning → 同一结果。
	path := writeCompatTBP(t, `result = 17`)

	legacyEnv := newTestEnv(t)
	if err := legacyEnv.RunTBPFile(path); err != nil {
		t.Fatalf("RunTBPFile: %v", err)
	}

	runnerEnv := newTestEnv(t)
	result, err := NewRunner().Run(runnerEnv, RunRequest{EntryPath: path})
	if err != nil {
		t.Fatalf("Runner.Run(.tbp): %v", err)
	}

	if got, want := legacyEnv.Globals()["result"].String(), result.Globals["result"].String(); got != want {
		t.Fatalf("result mismatch: RunTBPFile=%s Runner=%s", got, want)
	}
}

func TestRunScript_InjectsArgv(t *testing.T) {
	proj := t.TempDir()
	entry := filepath.Join(proj, "main.star")
	if err := os.WriteFile(entry, []byte(`got = argv
count = len(argv)`), 0644); err != nil {
		t.Fatalf("WriteFile(main.star): %v", err)
	}

	env := newTestEnv(t)
	if err := env.RunScript(entry, []string{"a", "b"}); err != nil {
		t.Fatalf("RunScript(argv): %v", err)
	}
	lst, ok := env.Globals()["got"].(*starlark.List)
	if !ok {
		t.Fatalf("got = %T, want *starlark.List", env.Globals()["got"])
	}
	if lst.Len() != 2 {
		t.Fatalf("len(argv) = %d, want 2", lst.Len())
	}
	if string(lst.Index(0).(starlark.String)) != "a" || string(lst.Index(1).(starlark.String)) != "b" {
		t.Fatalf("argv = %v, want [a b]", lst)
	}
	count, ok := env.Globals()["count"].(starlark.Int)
	if !ok {
		t.Fatalf("count = %T, want starlark.Int", env.Globals()["count"])
	}
	if n, _ := count.Int64(); n != 2 {
		t.Fatalf("count = %d, want 2", n)
	}
}

func TestRunScript_PopulatesGlobals(t *testing.T) {
	proj := t.TempDir()
	entry := filepath.Join(proj, "main.star")
	if err := os.WriteFile(entry, []byte(`alpha = 1
beta = "ok"`), 0644); err != nil {
		t.Fatalf("WriteFile(main.star): %v", err)
	}

	env := newTestEnv(t)
	if err := env.RunScript(entry); err != nil {
		t.Fatalf("RunScript(globals): %v", err)
	}
	if v := env.Globals()["alpha"]; v == nil || v.String() != "1" {
		t.Fatalf("alpha = %v, want 1", v)
	}
	if v := env.Globals()["beta"]; v == nil || v.String() != `"ok"` {
		t.Fatalf("beta = %v, want \"ok\"", v)
	}
}

func writeCompatTBP(t *testing.T, src string) string {
	t.Helper()
	b := &Bundle{
		Version: 2,
		Entry:   "//main.star",
		Role:    string(starlarkrt.RoleRun), // 纯 run 脚本 bundle；Role 空会在 SetRun 下保守拦截
		Files: map[string]string{
			"//main.star": base64.StdEncoding.EncodeToString(compileToStarc(t, src)),
		},
		Stdlib: map[string]string{},
	}
	data, err := starlarkrt.EncodeTBP(b)
	if err != nil {
		t.Fatalf("EncodeTBP: %v", err)
	}
	path := filepath.Join(t.TempDir(), "playbook.tbp")
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatalf("WriteFile(playbook.tbp): %v", err)
	}
	return path
}
