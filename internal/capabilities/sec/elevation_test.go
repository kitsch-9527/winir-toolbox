package sec

import (
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

func thread() *starlark.Thread { return &starlark.Thread{Name: "test"} }

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestSecElevation_ExtraArg(t *testing.T) {
	_, err := SecElevation(thread(), nil, starlark.Tuple{starlark.String("x")}, nil)
	if err == nil {
		t.Error("expected error for unexpected positional arg")
	}
	if err != nil && !strings.Contains(err.Error(), "sec_elevation") {
		t.Errorf("error %q missing 'sec_elevation' prefix", err)
	}
}

// ── 行为（真实系统查询）────────────────────────────────────────────────────

func TestSecElevation_ReturnsBool(t *testing.T) {
	v, err := SecElevation(thread(), nil, starlark.Tuple{}, nil)
	if err != nil {
		t.Fatalf("SecElevation: %v", err)
	}
	if _, ok := v.(starlark.Bool); !ok {
		t.Errorf("result = %T, want starlark.Bool", v)
	}
}
