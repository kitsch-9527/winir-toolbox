package engine

import (
	"encoding/base64"
	"fmt"
	"strings"
	"testing"

	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
)

// ── 能力角色守卫（candidate-capability）──
// guardEngageRoleUnderRun：SetRun 下跑 role=engage 的 .tbp → 入口前可操作错误；
// SetEngage 恒放行；run 角色两 set 放行；.star/.starc 不受 gate。

func makeRoleBundle(t *testing.T, role string, needs []string) *Bundle {
	t.Helper()
	return &Bundle{
		Version: 2,
		Entry:   "//main.star",
		Role:    role,
		Needs:   needs,
		Files:   map[string]string{"//main.star": base64.StdEncoding.EncodeToString(compileToStarc(t, `result = 1`))},
		Stdlib:  map[string]string{},
	}
}

func TestRoleGuard_EngageBundleUnderRunEnv_FailsActionable(t *testing.T) {
	b := makeRoleBundle(t, string(starlarkrt.RoleEngage), []string{"out_json", "finalize_manifest"})
	env, err := NewRunEnv("en")
	if err != nil {
		t.Fatalf("NewRunEnv: %v", err)
	}
	err = env.RunTBP(b)
	if err == nil {
		t.Fatal("expected error running engage bundle under SetRun, got nil")
	}
	if !strings.Contains(err.Error(), "toolbox-engage") {
		t.Errorf("error = %v, want actionable hint mentioning toolbox-engage", err)
	}
	if !strings.Contains(err.Error(), "out_json") {
		t.Errorf("error = %v, want engage builtin name mentioned", err)
	}
}

func TestRoleGuard_EngageBundleUnderEngageEnv_Succeeds(t *testing.T) {
	b := makeRoleBundle(t, string(starlarkrt.RoleEngage), []string{"out_json"})
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	if err := env.RunTBP(b); err != nil {
		t.Fatalf("engage bundle under SetEngage should run: %v", err)
	}
}

func TestRoleGuard_RunBundle_RunsUnderBoth(t *testing.T) {
	for _, mkEnv := range []func(string) (*StarlarkEnv, error){NewRunEnv, NewStarlarkEnv} {
		env, err := mkEnv("en")
		if err != nil {
			t.Fatalf("env: %v", err)
		}
		b := makeRoleBundle(t, string(starlarkrt.RoleRun), nil)
		if err := env.RunTBP(b); err != nil {
			t.Fatalf("run bundle should run: %v", err)
		}
	}
}

func TestRoleGuard_UnknownRole_BlockedUnderRun(t *testing.T) {
	// 遗留 bundle（Role=""）→ 保守当 engage → SetRun 下拦截 + 可操作错误。
	b := makeRoleBundle(t, "", nil)
	env, err := NewRunEnv("en")
	if err != nil {
		t.Fatalf("NewRunEnv: %v", err)
	}
	err = env.RunTBP(b)
	if err == nil {
		t.Fatal("expected conservative block for unknown role under SetRun, got nil")
	}
	if !strings.Contains(err.Error(), "toolbox-engage") {
		t.Errorf("error = %v, want actionable hint for unknown role", err)
	}
}

func TestRoleGuard_UnknownRole_AllowedUnderEngageEnv(t *testing.T) {
	// 遗留 bundle（Role=""）在 SetEngage（auto-mode/collect）→ 放行（不回归旧 bundle）。
	b := makeRoleBundle(t, "", nil)
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	if err := env.RunTBP(b); err != nil {
		t.Fatalf("legacy bundle under SetEngage should run: %v", err)
	}
}

func TestRoleGuard_StarEntry_NotBlockedUnderRun(t *testing.T) {
	// .star 源码（dev 模式）不携带存储的角色 → 不受 gate（即使其内容可能 engage）。
	proj := t.TempDir()
	entry := writeRunnerScript(t, proj, "main.star", []byte("x = 1"))
	env, err := NewRunEnv("en")
	if err != nil {
		t.Fatalf("NewRunEnv: %v", err)
	}
	if err := env.RunScript(entry); err != nil {
		t.Fatalf("RunScript(.star) should not be gate-blocked: %v", err)
	}
}

func TestGuardEngageRoleUnderRun_NonTBP_NotBlocked(t *testing.T) {
	// 纯函数：非 TBP 入口（Star/Starc）恒不拦截。
	env, _ := NewRunEnv("en")
	plan := RunPlan{EntryKind: RunEntryKindStar, Role: string(starlarkrt.RoleEngage)}
	if blocked, err := guardEngageRoleUnderRun(env, plan); blocked || err != nil {
		t.Fatalf("non-TBP entry blocked = %v err=%v, want not blocked", blocked, err)
	}
	plan2 := RunPlan{EntryKind: RunEntryKindStarc, Role: ""}
	if blocked, err := guardEngageRoleUnderRun(env, plan2); blocked || err != nil {
		t.Fatalf("starc entry blocked = %v err=%v, want not blocked", blocked, err)
	}
}

func TestWrapLoadError_EngageOnlyName_Disambiguates(t *testing.T) {
	// 防御纵深：@std 模块缺 EngageOnly builtin（out_json）→ 报 engage 专属提示，
	// 而非笼统的"剧本比引擎新"。nil loader 即可（wrapLoadError 只读 label+err）。
	ml := &ModuleLoader{}
	l := starlarkrt.Label{Repo: starlarkrt.StdlibRepo, Flat: "mymod"}
	err := ml.wrapLoadError(l, fmt.Errorf("predeclared variable out_json is uninitialized"))
	if !strings.Contains(err.Error(), "toolbox-engage") {
		t.Errorf("error = %v, want engage actionable hint mentioning toolbox-engage", err)
	}
	if strings.Contains(err.Error(), "重新打包") {
		t.Errorf("error = %v, want engage hint NOT the generic 重新打包", err)
	}
}

func TestWrapLoadError_NonEngageMissing_KeepsGeneric(t *testing.T) {
	// 非 EngageOnly 缺名（nonexistent_builtin）→ 仍走"剧本比引擎新"一般提示。
	ml := &ModuleLoader{}
	l := starlarkrt.Label{Repo: starlarkrt.StdlibRepo, Flat: "mymod"}
	err := ml.wrapLoadError(l, fmt.Errorf("predeclared variable nonexistent_builtin is uninitialized"))
	if !strings.Contains(err.Error(), "重新打包") {
		t.Errorf("error = %v, want generic 重新打包 hint", err)
	}
}
