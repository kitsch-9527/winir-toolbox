package starlark

import "testing"

func TestIsEngageRole_Exact(t *testing.T) {
	cases := []struct {
		role string
		want bool
	}{
		{string(RoleEngage), true},  // "engage"
		{string(RoleUnknown), true}, // "" 遗留/未知 → 保守 engage
		{string(RoleRun), false},    // "run" → 唯一跑 run 的角色
	}
	for _, c := range cases {
		if got := IsEngageRole(c.role); got != c.want {
			t.Errorf("IsEngageRole(%q) = %v, want %v", c.role, got, c.want)
		}
	}
}
