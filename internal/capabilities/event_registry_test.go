package capabilities

import "testing"

// ── 注册表：event 域 + CapabilityBuiltinNames 并入 ───────────────────
// EventBuiltins() 已折叠进单一声明切片 allBuiltinDefs，域级测试
// 改为断言该域名字在 AllBuiltinDefs 中按序连续出现且 Fn 非 nil。

func TestEventBuiltins(t *testing.T) {
	checkDomainDefs(t, "event_export", "eventlog_read")
}

func TestCapabilityBuiltinNames_IncludesEvent(t *testing.T) {
	names := CapabilityBuiltinNames()
	seen := make(map[string]bool, len(names))
	for _, n := range names {
		if seen[n] {
			t.Errorf("duplicate capability name %q", n)
		}
		seen[n] = true
	}
	for _, name := range []string{"event_export", "eventlog_read"} {
		if !seen[name] {
			t.Errorf("CapabilityBuiltinNames missing %q", name)
		}
	}
}
