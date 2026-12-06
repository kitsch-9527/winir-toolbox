package engine

import (
	"encoding/base64"
	"encoding/hex"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
)

func TestRunnerPlan_ClassifiesStarEntry(t *testing.T) {
	root := t.TempDir()
	entry := filepath.Join(root, "main.star")
	writeRunnerPlanFile(t, entry, []byte("result = 1"))

	plan, err := PlanRun(RunRequest{EntryPath: entry})
	if err != nil {
		t.Fatalf("PlanRun(.star): %v", err)
	}
	if got, want := plan.EntryKind, RunEntryKindStar; got != want {
		t.Fatalf("EntryKind = %v, want %v", got, want)
	}
}

func TestRunnerPlan_ClassifiesStarcEntry(t *testing.T) {
	root := t.TempDir()
	entry := filepath.Join(root, "main.starc")
	writeRunnerPlanFile(t, entry, compileToStarc(t, `result = 1`))

	plan, err := PlanRun(RunRequest{EntryPath: entry})
	if err != nil {
		t.Fatalf("PlanRun(.starc): %v", err)
	}
	if got, want := plan.EntryKind, RunEntryKindStarc; got != want {
		t.Fatalf("EntryKind = %v, want %v", got, want)
	}
}

func TestRunnerPlan_ClassifiesTbpEntry(t *testing.T) {
	entry := writeRunnerPlanTBP(t)

	plan, err := PlanRun(RunRequest{EntryPath: entry})
	if err != nil {
		t.Fatalf("PlanRun(.tbp): %v", err)
	}
	if got, want := plan.EntryKind, RunEntryKindTBP; got != want {
		t.Fatalf("EntryKind = %v, want %v", got, want)
	}
	if got, want := plan.CanonicalEntry, "//main.star"; got != want {
		t.Fatalf("CanonicalEntry = %q, want %q", got, want)
	}
	if plan.StdlibSource.Kind != RunSourceBundle || plan.OfficialSource.Kind != RunSourceBundle || plan.ProjectSource.Kind != RunSourceBundle {
		t.Fatalf("tbp sources = %#v / %#v / %#v, want bundle sources", plan.StdlibSource, plan.OfficialSource, plan.ProjectSource)
	}
	if got, want := plan.ProjectSource.Files["//main.star"], ""; got == want {
		t.Fatal("ProjectSource.Files missing bundle entry")
	}
}

func TestRunnerPlan_ResolvesProjectRootForScript(t *testing.T) {
	root := t.TempDir()
	writeRunnerPlanFile(t, filepath.Join(root, starlarkrt.ProjectRootMarker), []byte(""))
	appDir := filepath.Join(root, "apps")
	entry := filepath.Join(appDir, "main.star")
	writeRunnerPlanFile(t, entry, []byte("result = 1"))

	plan, err := PlanRun(RunRequest{EntryPath: entry})
	if err != nil {
		t.Fatalf("PlanRun(project root): %v", err)
	}
	if got, want := plan.ProjectRoot, root; got != want {
		t.Fatalf("ProjectRoot = %q, want %q", got, want)
	}
}

func TestRunnerPlan_ResolvesCanonicalEntryForScript(t *testing.T) {
	root := t.TempDir()
	writeRunnerPlanFile(t, filepath.Join(root, starlarkrt.ProjectRootMarker), []byte(""))
	appDir := filepath.Join(root, "apps")
	entry := filepath.Join(appDir, "main.star")
	writeRunnerPlanFile(t, entry, []byte("result = 1"))

	plan, err := PlanRun(RunRequest{EntryPath: entry})
	if err != nil {
		t.Fatalf("PlanRun(canonical): %v", err)
	}
	if got, want := plan.CanonicalEntry, "//apps/main.star"; got != want {
		t.Fatalf("CanonicalEntry = %q, want %q", got, want)
	}
	if plan.StdlibSource.Kind != RunSourceEnvStdlib || plan.OfficialSource.Kind != RunSourceEnvStdlib {
		t.Fatalf("stdlib sources = %#v / %#v, want env stdlib", plan.StdlibSource, plan.OfficialSource)
	}
	if got, want := plan.ProjectSource, (RunSource{Kind: RunSourceDisk, Root: root}); !reflect.DeepEqual(got, want) {
		t.Fatalf("ProjectSource = %#v, want %#v", got, want)
	}
}

func TestRunnerPlan_ResolvesStarcSourcesAtEntryDirectory(t *testing.T) {
	root := t.TempDir()
	entryDir := filepath.Join(root, "apps")
	entry := filepath.Join(entryDir, "main.starc")
	writeRunnerPlanFile(t, entry, compileToStarc(t, `result = 1`))

	plan, err := PlanRun(RunRequest{EntryPath: entry})
	if err != nil {
		t.Fatalf("PlanRun(.starc): %v", err)
	}
	if got, want := plan.ProjectRoot, entryDir; got != want {
		t.Fatalf("ProjectRoot = %q, want %q", got, want)
	}
	if got, want := plan.CanonicalEntry, "//main.star"; got != want {
		t.Fatalf("CanonicalEntry = %q, want %q", got, want)
	}
	if got, want := plan.ProjectSource, (RunSource{Kind: RunSourceDisk, Root: entryDir}); !reflect.DeepEqual(got, want) {
		t.Fatalf("ProjectSource = %#v, want %#v", got, want)
	}
}

func TestRunnerPlan_RejectsMissingEntry(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.star")

	_, err := PlanRun(RunRequest{EntryPath: missing})
	if err == nil {
		t.Fatal("PlanRun(missing): got nil error, want error")
	}
}

func TestRunnerPlan_CarriesArgv(t *testing.T) {
	root := t.TempDir()
	entry := filepath.Join(root, "main.star")
	writeRunnerPlanFile(t, entry, []byte("result = argv"))
	argv := []string{"--lang", "zh"}

	plan, err := PlanRun(RunRequest{EntryPath: entry, Argv: argv})
	if err != nil {
		t.Fatalf("PlanRun(argv): %v", err)
	}
	if !reflect.DeepEqual(plan.Argv, argv) {
		t.Fatalf("Argv = %#v, want %#v", plan.Argv, argv)
	}
}

func TestRunnerPlan_ResolvesAbstractTestContext(t *testing.T) {
	root := findProjectRoot(t)
	entry := filepath.Join(root, "starlark", "tests", "ctx.star")

	plan, err := PlanRun(RunRequest{
		EntryPath:   entry,
		TestContext: &RunTestContext{File: "starlark/tests/ctx.star"},
	})
	if err != nil {
		t.Fatalf("PlanRun(test context): %v", err)
	}
	if plan.TestContext == nil {
		t.Fatal("TestContext = nil, want resolved context")
	}
	if got, want := plan.TestContext.File, "starlark/tests/ctx.star"; got != want {
		t.Fatalf("TestContext.File = %q, want %q", got, want)
	}
	if got, want := plan.TestContext.Root, root; got != want {
		t.Fatalf("TestContext.Root = %q, want %q", got, want)
	}
}

func TestRunnerPlan_PreservesKeyHexForBundle(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	data, err := starlarkrt.EncryptTBP(runnerPlanBundle(t), key)
	if err != nil {
		t.Fatalf("EncryptTBP: %v", err)
	}
	path := filepath.Join(t.TempDir(), "enc.tbp")
	writeRunnerPlanFile(t, path, data)

	// 无 key → planning 报错（解密属 engage 域，run 剥离）。
	if _, err := PlanRun(RunRequest{EntryPath: path}); err == nil {
		t.Fatal("PlanRun(encrypted, no key): got nil error, want error")
	}

	// 正确 key → planning 成功，Entry 与 sources 已解码到位。
	plan, err := PlanRun(RunRequest{EntryPath: path, KeyHex: hex.EncodeToString(key)})
	if err != nil {
		t.Fatalf("PlanRun(encrypted, with key): %v", err)
	}
	if got, want := plan.EntryKind, RunEntryKindTBP; got != want {
		t.Fatalf("EntryKind = %v, want %v", got, want)
	}
	if got, want := plan.CanonicalEntry, "//main.star"; got != want {
		t.Fatalf("CanonicalEntry = %q, want %q", got, want)
	}
	if plan.ProjectSource.Kind != RunSourceBundle || plan.ProjectSource.Files["//main.star"] == "" {
		t.Fatal("ProjectSource not materialized from encrypted bundle")
	}
}

func writeRunnerPlanFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("MkdirAll(%q): %v", path, err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatalf("WriteFile(%q): %v", path, err)
	}
}

// runnerPlanBundle 构造可执行 v2 Bundle（入口 result = 1）。
func runnerPlanBundle(t *testing.T) *Bundle {
	t.Helper()
	return &Bundle{
		Version: 2,
		Entry:   "//main.star",
		Files: map[string]string{
			"//main.star": base64.StdEncoding.EncodeToString(compileToStarc(t, `result = 1`)),
		},
		Stdlib: map[string]string{},
	}
}

func writeRunnerPlanTBP(t *testing.T) string {
	t.Helper()
	data, err := starlarkrt.EncodeTBP(runnerPlanBundle(t))
	if err != nil {
		t.Fatalf("EncodeTBP: %v", err)
	}
	path := filepath.Join(t.TempDir(), "playbook.tbp")
	writeRunnerPlanFile(t, path, data)
	return path
}
