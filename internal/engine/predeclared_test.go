package engine

import (
	"testing"

	"github.com/kitsch-9527/winir-toolbox/internal/capabilities"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
)

// expectedPredeclaredKeys 计算某 set 的精确期望键集，从单一并集函数
// capabilities.CapabilitiesPredeclaredNameSet() 派生（语言原语 + 动作 builtin +
// __test_file__ + 能力全表，.1 C 消灭并集三处拼装）：
// - 扣除不进 env.predeclared 的 argv / __test_file__（argv 经 runEntry 注入 ext，
// __test_file__ 经 runEntry 注入框架模块 ext）
// - SetRun 再扣除 4 个 EngageOnly 编排 builtin（out_csv/out_json/out_text/finalize_manifest）
func expectedPredeclaredKeys(set PredeclaredSet) map[string]bool {
	keys := capabilities.CapabilitiesPredeclaredNameSet()
	delete(keys, "__test_file__") // runEntry 注入 ext，不进 env.predeclared
	delete(keys, "argv")          // runEntry 注入 ext，不进 env.predeclared
	if set == SetRun {
		for _, b := range actionBuiltinTable {
			if b.EngageOnly {
				delete(keys, b.Name)
			}
		}
	}
	return keys
}

func assertExactPredeclaredKeys(t *testing.T, env *StarlarkEnv, want map[string]bool) {
	t.Helper()
	got := env.predeclared
	if len(got) != len(want) {
		t.Fatalf("predeclared has %d keys, want %d", len(got), len(want))
	}
	for name := range want {
		if _, ok := got[name]; !ok {
			t.Errorf("missing predeclared %q", name)
		}
	}
	for name := range got {
		if !want[name] {
			t.Errorf("unexpected predeclared %q", name)
		}
	}
}

func TestNewEnv_SetRun_ExactKeys(t *testing.T) {
	env, err := NewEnv("en", SetRun)
	if err != nil {
		t.Fatalf("NewEnv: %v", err)
	}
	assertExactPredeclaredKeys(t, env, expectedPredeclaredKeys(SetRun))
}

func TestNewEnv_SetEngage_ExactKeys(t *testing.T) {
	env, err := NewEnv("en", SetEngage)
	if err != nil {
		t.Fatalf("NewEnv: %v", err)
	}
	assertExactPredeclaredKeys(t, env, expectedPredeclaredKeys(SetEngage))
}

func TestNewStarlarkEnv_WiresSetEngage(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	assertExactPredeclaredKeys(t, env, expectedPredeclaredKeys(SetEngage))
}

func TestNewRunEnv_WiresSetRun(t *testing.T) {
	env, err := NewRunEnv("en")
	if err != nil {
		t.Fatalf("NewRunEnv: %v", err)
	}
	assertExactPredeclaredKeys(t, env, expectedPredeclaredKeys(SetRun))
}

// TestActionBuiltinTable_MatchesCatalog 断言 actionBuiltinTable（单张带构造器的表）与
// internal/starlark.ActionBuiltinCatalog（名册）逐项一致——与 internal/engine init 不变量同断言，
// 测试径显式兜底（implByName 与名册合并后的双向一致性保留）。
func TestActionBuiltinTable_MatchesCatalog(t *testing.T) {
	catalog := starlarkrt.ActionBuiltinCatalog()
	if len(actionBuiltinTable) != len(catalog) {
		t.Fatalf("actionBuiltinTable = %d entries, catalog = %d entries", len(actionBuiltinTable), len(catalog))
	}
	catEng := make(map[string]bool, len(catalog))
	for _, a := range catalog {
		catEng[a.Name] = a.EngageOnly
	}
	for _, b := range actionBuiltinTable {
		wantEng, ok := catEng[b.Name]
		if !ok {
			t.Errorf("table name %q not in catalog", b.Name)
			continue
		}
		if b.EngageOnly != wantEng {
			t.Errorf("table %q EngageOnly=%v, want %v (catalog)", b.Name, b.EngageOnly, wantEng)
		}
		if b.Build == nil {
			t.Errorf("table %q has nil Build", b.Name)
		}
	}
	tableNames := make(map[string]bool, len(actionBuiltinTable))
	for _, b := range actionBuiltinTable {
		tableNames[b.Name] = true
	}
	for _, a := range catalog {
		if !tableNames[a.Name] {
			t.Errorf("catalog name %q not in table", a.Name)
		}
	}
}
