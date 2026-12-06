package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
)

// capabilityProfile 的 hermetic 测试用内存源码映射（不触仓库磁盘），镜像真实 @std/@lib
// 模块的最小结构。被测试对象是派生逻辑本身（角色 + Needs），非打包链路。

// engageFixtureSourceMap 构造镜像真实结构的 engage-bearing 最小模块：
// - @std:out（out.star）结构上引用裸 out_json（wrapper 内），但不在 engage 集合
// - @std:report（report.star）引用 out.json + 裸 finalize_manifest
// - @lib:run / @lib:collect / @lib:enrich 各自 reach @std:report 或 out.json
func engageFixtureSourceMap(entrySrc string) map[string]string {
	return map[string]string{
		"//main.star": entrySrc,

		starlarkrt.CanonicalKey(starlarkrt.StdlibRepo, "tools/out.star"): `
def _out_json(data, path): return _builtin(data, path)
out = struct(json = _out_json, table = _builtin, csv_stdout = _builtin, json_stdout = _builtin)
`,

		starlarkrt.CanonicalKey(starlarkrt.StdlibRepo, "tools/report.star"): `
load("@std:out", "out")
def session(name):
    def _write(path): out.json({}, path = path)
    def _finalize():
        finalize_manifest(output_dir = "d", remove_dir = True)
    return struct(write = _write, finalize = _finalize)
report = struct(session = session, source = _source)
`,

		starlarkrt.CanonicalKey(starlarkrt.OfficialRepo, "official/run.star"): `
load("@std:report", "report")
load("@std:out", "out")
def run(config, product):
    rep = report.session(config["name"])
    rep.write("report.json")
    rep.finalize()
`,

		starlarkrt.CanonicalKey(starlarkrt.OfficialRepo, "official/collect.star"): `
load("@std:report", "report")
def collect(workdir, name, module, output, label, action):
    return [report.source(module, output, label)]
`,

		starlarkrt.CanonicalKey(starlarkrt.OfficialRepo, "official/enrich.star"): `
load("@std:out", "out")
def enrich(ctx):
    out.json({"x": 1}, path = "fileinfo_manifest.json", indent = 2)
`,
	}
}

func TestProfile_RunRole_LoadsStdOutOnly(t *testing.T) {
	// 只加载 @std:out 的 action（cli 型）→ role=run。out.star 虽结构上引用裸 out_json，
	// 但不在 engage 集合 → 不误报（误报陷阱守卫）。
	srcs := engageFixtureSourceMap(`load("@std:out", "out")
x = out.table([])`)
	p := capabilityProfile(srcs, "//main.star")
	if p.Role != starlarkrt.RoleRun {
		t.Fatalf("Role = %q, want %q", p.Role, starlarkrt.RoleRun)
	}
	if len(p.Needs) != 0 {
		t.Errorf("Needs = %v, want empty (out.star bare out_json must not count)", p.Needs)
	}
}

func TestProfile_EngageRole_FromLibRun(t *testing.T) {
	// 复合行动入口加载 @lib:run → role=engage；Needs 含 out_json（经 out.json）与
	// finalize_manifest（经 @std:report）。
	srcs := engageFixtureSourceMap(`load("@lib:run", "run")
CFG = {"name": "software_list"}
run(CFG, None)`)
	p := capabilityProfile(srcs, "//main.star")
	if p.Role != starlarkrt.RoleEngage {
		t.Fatalf("Role = %q, want %q", p.Role, starlarkrt.RoleEngage)
	}
	got := map[string]bool{}
	for _, n := range p.Needs {
		got[n] = true
	}
	for _, want := range []string{"out_json", "finalize_manifest"} {
		if !got[want] {
			t.Errorf("Needs missing %q (got %v)", want, p.Needs)
		}
	}
}

func TestProfile_EngageRole_FromLibCollect(t *testing.T) {
	// 直接加载 @lib:collect → engage（其代码 reach @std:report）。
	srcs := engageFixtureSourceMap(`load("@lib:collect", "collect")
r = collect("d", "n", "m", "o", "l", None)`)
	p := capabilityProfile(srcs, "//main.star")
	if p.Role != starlarkrt.RoleEngage {
		t.Fatalf("Role = %q, want %q", p.Role, starlarkrt.RoleEngage)
	}
}

func TestProfile_EngageRole_FromStdReport(t *testing.T) {
	// 直接加载 @std:report（不经 @lib:run）→ engage（report 是 engage 终端模块）。
	srcs := engageFixtureSourceMap(`load("@std:report", "report")
r = report.session("x")`)
	p := capabilityProfile(srcs, "//main.star")
	if p.Role != starlarkrt.RoleEngage {
		t.Fatalf("Role = %q, want %q", p.Role, starlarkrt.RoleEngage)
	}
}

func TestProfile_DeepLoad_DoesNotEngage(t *testing.T) {
	// 入口直载的项目模块深层 load @lib:collect（cli 场景：cli → cli/startup.star →
	// //action/startup_items/product.star → //lib/registry/reg_export.star → @lib:run）。
	// 入口 main.star 自身并不直载编排模块、也不调用编排 → 按「入口直载门」判 run。
	srcs := engageFixtureSourceMap(`load(":helper.star", "h")
h()`)
	srcs["//helper.star"] = `load("@lib:collect", "collect")
def h(): collect("d", "n", "m", "o", "l", None)`
	p := capabilityProfile(srcs, "//main.star")
	if p.Role != starlarkrt.RoleRun {
		t.Fatalf("Role = %q, want %q (deep load must not count; only entry direct load)", p.Role, starlarkrt.RoleRun)
	}
}

func TestProfile_NoModules_Run(t *testing.T) {
	// 纯语言 action（不 load 任何 engage 模块）→ run、Needs 空。
	srcs := map[string]string{"//main.star": "x = 1"}
	p := capabilityProfile(srcs, "//main.star")
	if p.Role != starlarkrt.RoleRun {
		t.Fatalf("Role = %q, want %q", p.Role, starlarkrt.RoleRun)
	}
	if len(p.Needs) != 0 {
		t.Errorf("Needs = %v, want empty", p.Needs)
	}
}

// ── 接入 pack() 的集成测试（真实仓库 stdlib 树）────────────────────────────

func TestPack_SetsRole_FromFixtures(t *testing.T) {
	// 真实 repo starlark/ 树驱动的端到端：pack 一个 load @lib:run 的入口 → Role=engage。
	// 依赖仓库磁盘（集成测试，非 hermetic）。
	root := starlarkrt.FindProjectRoot(mustWd(t))
	if root == "" {
		t.Skip("repo root not found")
	}
	proj := t.TempDir()
	if err := os.WriteFile(filepath.Join(proj, "main.star"),
		[]byte(`load("@lib:run", "run")
CFG = {"name": "software_list"}
run(CFG, None)`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(proj, starlarkrt.ProjectRootMarker), []byte(""), 0644); err != nil {
		t.Fatal(err)
	}

	data, err := pack(filepath.Join(proj, "main.star"), filepath.Join(root, "starlark"), false, nil)
	if err != nil {
		t.Fatalf("pack: %v", err)
	}
	b, _, err := starlarkrt.DecodeTBP(data)
	if err != nil {
		t.Fatalf("DecodeTBP: %v", err)
	}
	if b.Role != string(starlarkrt.RoleEngage) {
		t.Errorf("Role = %q, want %q", b.Role, starlarkrt.RoleEngage)
	}
	if len(b.Needs) == 0 {
		t.Errorf("Needs empty, want engage builtin names")
	}
}

func TestPack_SetsRoleRun_ForPureAction(t *testing.T) {
	// 纯 action（不 load engage 模块）→ Role=run。
	proj := t.TempDir()
	if err := os.WriteFile(filepath.Join(proj, "main.star"), []byte("x = 1"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(proj, starlarkrt.ProjectRootMarker), []byte(""), 0644); err != nil {
		t.Fatal(err)
	}
	stdlib := t.TempDir()
	if err := os.MkdirAll(filepath.Join(stdlib, "lib"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stdlib, "lib", "reg.star"), []byte("x = 1"), 0644); err != nil {
		t.Fatal(err)
	}

	data, err := pack(filepath.Join(proj, "main.star"), stdlib, false, nil)
	if err != nil {
		t.Fatalf("pack: %v", err)
	}
	b, _, err := starlarkrt.DecodeTBP(data)
	if err != nil {
		t.Fatalf("DecodeTBP: %v", err)
	}
	if b.Role != string(starlarkrt.RoleRun) {
		t.Errorf("Role = %q, want %q", b.Role, starlarkrt.RoleRun)
	}
}

func TestPack_Cli_IsRunRole(t *testing.T) {
	// 真实 cli 交付物：实测打包后的 cli.tbp 在 SetRun 下可跑（其 svc/startup 复用 engage
	// 产品模块的纯 collect_rows()，结构上 load 到 @lib:run 但从未调用编排 builtin）。
	// 「入口直载门」→ 入口 main.star 只直载 @std:cli/@std:out/@std:util + cli 域模块，
	// 不直载编排接缝 → role=run。这是用户确认的关键用例。
	root := starlarkrt.FindProjectRoot(mustWd(t))
	if root == "" {
		t.Skip("repo root not found")
	}
	entry := filepath.Join(root, "samples", "action", "cli", "main.star")
	data, err := pack(entry, filepath.Join(root, "starlark"), false, nil)
	if err != nil {
		t.Fatalf("pack(cli): %v", err)
	}
	b, _, err := starlarkrt.DecodeTBP(data)
	if err != nil {
		t.Fatalf("DecodeTBP: %v", err)
	}
	if b.Role != string(starlarkrt.RoleRun) {
		t.Fatalf("cli Role = %q, want %q", b.Role, starlarkrt.RoleRun)
	}
	if len(b.Needs) != 0 {
		t.Errorf("cli Needs = %v, want empty", b.Needs)
	}
}

// ── engage 集合诚实性同步门禁（读真实仓库树）──────────────────────────────

// TestEngageModuleSync_OnRepoTree 锁定 engageModuleKeys 与真实仓库 @std/@lib 源码的
// 一致性：每个 EngageOnly 质点须被至少一个 engage 模块源触达（裸名或 out.* 委托）。
// 防止 catalog 加第 5 个 EngageOnly builtin 而无人接线，或某模块被新引入 engage 引用
// 却未入集合——profile 就此静默声称 run-safe。
func TestEngageModuleSync_OnRepoTree(t *testing.T) {
	root := starlarkrt.FindProjectRoot(mustWd(t))
	if root == "" {
		t.Skip("repo root not found")
	}
	starlarkDir := filepath.Join(root, "starlark")

	sinkCovered := map[string]bool{}
	for key := range engageModuleKeys {
		src := readModuleSource(t, starlarkDir, key)
		for _, name := range starlarkrt.EngageOnlyNames() {
			if strings.Contains(src, name) || strings.Contains(src, engageSinks[name]) {
				sinkCovered[name] = true
			}
		}
	}
	var uncovered []string
	for _, name := range starlarkrt.EngageOnlyNames() {
		if !sinkCovered[name] {
			uncovered = append(uncovered, name)
		}
	}
	if len(uncovered) > 0 {
		t.Errorf("EngageOnly builtin(s) not reachable from any engage module: %v (wire a sink or extend the set)", uncovered)
	}
}

// readModuleSource 读 canonical key 对应模块在仓库 starlark/ 树下的源码。
func readModuleSource(t *testing.T, starlarkDir, key string) string {
	t.Helper()
	repo, rel := unkey(key)
	base := map[string]string{
		starlarkrt.OfficialRepo: filepath.Join(starlarkDir, "official"),
		starlarkrt.StdlibRepo:   starlarkDir,
	}[repo]
	if base == "" {
		t.Fatalf("repo %q has no source dir (only %s/%s)", repo, starlarkrt.StdlibRepo, starlarkrt.OfficialRepo)
	}
	// @lib 的 base 已是 official/ 目录，rel（"official/x.star"）带 official/ 前缀需剥去。
	if repo == starlarkrt.OfficialRepo {
		rel = strings.TrimPrefix(rel, "official/")
	}
	data, err := os.ReadFile(filepath.Join(base, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("read engage module %s: %v", key, err)
	}
	return string(data)
}

func mustWd(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	return wd
}
