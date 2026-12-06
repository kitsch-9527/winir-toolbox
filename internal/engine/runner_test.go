package engine

import (
	"encoding/base64"
	"reflect"
	"testing"

	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

func TestExecutor_ExecutesCanonicalEntry(t *testing.T) {
	proj := t.TempDir()
	writeRunnerScript(t, proj, "main.star", []byte("result = 42"))
	env := newTestEnv(t)
	exec := defaultExecutor{}
	plan := RunPlan{
		EntryKind:      RunEntryKindStar,
		ProjectRoot:    proj,
		CanonicalEntry: "//main.star",
		StdlibSource:   RunSource{Kind: RunSourceEnvStdlib},
		OfficialSource: RunSource{Kind: RunSourceEnvStdlib},
		ProjectSource:  RunSource{Kind: RunSourceDisk, Root: proj},
	}

	result, err := exec.Execute(env, plan)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if result.Globals == nil {
		t.Fatal("Globals = nil, want populated globals")
	}
	if v := env.Globals()["result"]; v == nil || v.String() != "42" {
		t.Fatalf("result = %v, want 42", v)
	}
}

func TestExecutor_InjectsArgv(t *testing.T) {
	proj := t.TempDir()
	entry := writeRunnerScript(t, proj, "main.star", []byte("got = argv\ncount = len(argv)"))
	_ = entry
	env := newTestEnv(t)
	exec := defaultExecutor{}
	plan := RunPlan{
		EntryKind:      RunEntryKindStar,
		ProjectRoot:    proj,
		CanonicalEntry: "//main.star",
		StdlibSource:   RunSource{Kind: RunSourceEnvStdlib},
		OfficialSource: RunSource{Kind: RunSourceEnvStdlib},
		ProjectSource:  RunSource{Kind: RunSourceDisk, Root: proj},
		Argv:           []string{"a", "b"},
	}

	result, err := exec.Execute(env, plan)
	if err != nil {
		t.Fatalf("Execute(argv): %v", err)
	}
	lst, ok := result.Globals["got"].(*starlark.List)
	if !ok {
		t.Fatalf("got = %T, want *starlark.List", result.Globals["got"])
	}
	if lst.Len() != 2 {
		t.Fatalf("len(argv) = %d, want 2", lst.Len())
	}
}

func TestExecutor_ReturnsRunResultGlobals(t *testing.T) {
	proj := t.TempDir()
	entry := writeRunnerScript(t, proj, "main.star", []byte("alpha = 1\nbeta = \"ok\""))
	_ = entry
	env := newTestEnv(t)
	exec := defaultExecutor{}
	plan := RunPlan{
		EntryKind:      RunEntryKindStar,
		ProjectRoot:    proj,
		CanonicalEntry: "//main.star",
		StdlibSource:   RunSource{Kind: RunSourceEnvStdlib},
		OfficialSource: RunSource{Kind: RunSourceEnvStdlib},
		ProjectSource:  RunSource{Kind: RunSourceDisk, Root: proj},
	}

	result, err := exec.Execute(env, plan)
	if err != nil {
		t.Fatalf("Execute(globals): %v", err)
	}
	if v := result.Globals["alpha"]; v == nil || v.String() != "1" {
		t.Fatalf("alpha = %v, want 1", v)
	}
	if v := result.Globals["beta"]; v == nil || v.String() != `"ok"` {
		t.Fatalf("beta = %v, want \"ok\"", v)
	}
}

func TestRunnerRun_ExecutesScriptRequest(t *testing.T) {
	proj := t.TempDir()
	entry := writeRunnerScript(t, proj, "main.star", []byte("result = 42"))
	root := writeRunnerScript(t, proj, starlarkrt.ProjectRootMarker, []byte(""))
	_ = root

	env := newTestEnv(t)
	runner := NewRunner()
	result, err := runner.Run(env, RunRequest{EntryPath: entry})
	if err != nil {
		t.Fatalf("Runner.Run(script): %v", err)
	}
	if v := result.Globals["result"]; v == nil || v.String() != "42" {
		t.Fatalf("result = %v, want 42", v)
	}
}

func TestRunnerRun_ExecutesBundleRequest(t *testing.T) {
	path := writeRunnerBundlePath(t, `result = 9`)
	env, err := NewRunEnv("en")
	if err != nil {
		t.Fatalf("NewRunEnv: %v", err)
	}
	runner := NewRunner()
	result, err := runner.Run(env, RunRequest{EntryPath: path})
	if err != nil {
		t.Fatalf("Runner.Run(bundle): %v", err)
	}
	if v := result.Globals["result"]; v == nil || v.String() != "9" {
		t.Fatalf("result = %v, want 9", v)
	}
}

func TestRunnerRun_ReturnsRunResult(t *testing.T) {
	proj := t.TempDir()
	entry := writeRunnerScript(t, proj, "main.star", []byte("alpha = 1"))
	env := newTestEnv(t)
	runner := NewRunner()

	result, err := runner.Run(env, RunRequest{EntryPath: entry})
	if err != nil {
		t.Fatalf("Runner.Run(result): %v", err)
	}
	if result.Globals == nil {
		t.Fatal("Globals = nil, want result globals")
	}
}

func TestRunner_Run_DelegatesToInjectedExecutor(t *testing.T) {
	called := false
	runner := newRunner(ExecutorFunc(func(env *StarlarkEnv, plan RunPlan) (RunResult, error) {
		called = true
		if plan.EntryKind != RunEntryKindStar {
			t.Fatalf("plan.EntryKind = %v, want %v", plan.EntryKind, RunEntryKindStar)
		}
		return RunResult{Globals: nil}, nil
	}))

	proj := t.TempDir()
	entry := writeRunnerScript(t, proj, "main.star", []byte("result = 1"))
	if _, err := runner.Run(newTestEnv(t), RunRequest{EntryPath: entry}); err != nil {
		t.Fatalf("Runner.Run: %v", err)
	}
	if !called {
		t.Fatal("Executor was not called")
	}
}

func TestRunner_Run_ReturnsPlanError(t *testing.T) {
	_, err := NewRunner().Run(newTestEnv(t), RunRequest{})
	if err == nil {
		t.Fatal("Runner.Run error = nil, want plan error")
	}
}

func TestRunner_Run_DelegatesResolvedPlan(t *testing.T) {
	var got RunPlan
	runner := newRunner(ExecutorFunc(func(env *StarlarkEnv, plan RunPlan) (RunResult, error) {
		got = plan
		return RunResult{Globals: starlark.StringDict{}}, nil
	}))

	proj := t.TempDir()
	entry := writeRunnerScript(t, proj, "main.star", []byte("result = 1"))
	if _, err := runner.Run(newTestEnv(t), RunRequest{EntryPath: entry}); err != nil {
		t.Fatalf("Runner.Run: %v", err)
	}
	if got.EntryKind != RunEntryKindStar {
		t.Fatalf("delegated plan kind = %v, want star", got.EntryKind)
	}
}

func TestRunScript_MatchesRunnerRun_ForStar(t *testing.T) {
	proj := t.TempDir()
	entry := writeRunnerScript(t, proj, "main.star", []byte("result = 42"))
	_ = writeRunnerScript(t, proj, starlarkrt.ProjectRootMarker, []byte(""))

	legacyEnv := newTestEnv(t)
	if err := legacyEnv.RunScript(entry, []string{"a", "b"}); err != nil {
		t.Fatalf("RunScript(.star): %v", err)
	}

	runnerEnv := newTestEnv(t)
	result, err := NewRunner().Run(runnerEnv, RunRequest{EntryPath: entry, Argv: []string{"a", "b"}})
	if err != nil {
		t.Fatalf("Runner.Run(.star): %v", err)
	}

	if got, want := legacyEnv.Globals()["result"].String(), result.Globals["result"].String(); got != want {
		t.Fatalf("result mismatch: RunScript=%s Runner=%s", got, want)
	}
}

func TestRunScript_MatchesRunnerRun_ForStarc(t *testing.T) {
	proj := t.TempDir()
	entry := writeRunnerScript(t, proj, "main.starc", compileToStarc(t, "result = 24"))

	legacyEnv := newTestEnv(t)
	if err := legacyEnv.RunScript(entry, []string{"x"}); err != nil {
		t.Fatalf("RunScript(.starc): %v", err)
	}

	runnerEnv := newTestEnv(t)
	result, err := NewRunner().Run(runnerEnv, RunRequest{EntryPath: entry, Argv: []string{"x"}})
	if err != nil {
		t.Fatalf("Runner.Run(.starc): %v", err)
	}

	if got, want := legacyEnv.Globals()["result"].String(), result.Globals["result"].String(); got != want {
		t.Fatalf("result mismatch: RunScript=%s Runner=%s", got, want)
	}
}

func TestRunResult_IsExplicitOutputContract(t *testing.T) {
	typeOf := reflect.TypeOf(RunResult{})
	if typeOf.NumField() != 1 {
		t.Fatalf("RunResult field count = %d, want 1", typeOf.NumField())
	}
	if got, want := typeOf.Field(0).Name, "Globals"; got != want {
		t.Fatalf("RunResult first field = %q, want %q", got, want)
	}
}

func TestRunPlan_IsPureDataContract(t *testing.T) {
	typeOf := reflect.TypeOf(RunPlan{})
	for i := 0; i < typeOf.NumField(); i++ {
		f := typeOf.Field(i)
		if f.Type.Kind() == reflect.Interface {
			t.Fatalf("RunPlan field %q is interface, want pure data only", f.Name)
		}
		if f.Type.PkgPath() == "go.starlark.net/starlark" {
			t.Fatalf("RunPlan field %q leaks runtime starlark type", f.Name)
		}
	}

	sourceType := reflect.TypeOf(RunSource{})
	for i := 0; i < sourceType.NumField(); i++ {
		f := sourceType.Field(i)
		if f.Type.Kind() == reflect.Interface {
			t.Fatalf("RunSource field %q is interface, want pure data only", f.Name)
		}
	}
}

func TestRunner_IsSinglePublicExecutionFacade(t *testing.T) {
	// 架构门禁：Runner 是单一窄而深的入口执行面 —— 公开方法只有 Run，
	// 不能重新长出 Plan / Execute / Resolution 等并列公开方法（防浅接口税回潮）。
	// 注：对 Runner 接口类型本身 reflect（NewRunner() 返回的具体实现无约束）。
	ty := reflect.TypeOf((*Runner)(nil)).Elem()
	if n := ty.NumMethod(); n != 1 {
		t.Fatalf("Runner public methods = %d, want 1 (Run)", n)
	}
	m, ok := ty.MethodByName("Run")
	if !ok {
		t.Fatal("Runner has no Run method, want Run as the single public seam")
	}
	if mt := m.Type; mt.NumIn() != 2 || mt.NumOut() != 2 {
		t.Fatalf("Runner.Run signature = %v, want (env, req) (RunResult, error)", mt)
	}
}

func writeRunnerScript(t *testing.T, root, rel string, data []byte) string {
	t.Helper()
	path := rel
	if root != "" {
		path = root + "/" + rel
	}
	writeRunnerPlanFile(t, path, data)
	return path
}

func writeRunnerBundlePath(t *testing.T, src string) string {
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
	path := t.TempDir() + "/playbook.tbp"
	writeRunnerPlanFile(t, path, data)
	return path
}
