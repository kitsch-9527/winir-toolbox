package capabilities

import "testing"

// ── 注册表：network 域 + CapabilityBuiltinNames 并入 ───────────────────
// NetworkBuiltins() 已折叠进单一声明切片 allBuiltinDefs，域级测试
// 改为断言该域名字在 AllBuiltinDefs 中按序连续出现且 Fn 非 nil。

func TestNetworkBuiltins(t *testing.T) {
	checkDomainDefs(t, "network_ports", "network_wfp", "network_if", "network_route", "network_adapter_detail")
}

func TestCapabilityBuiltinNames_IncludesNetwork(t *testing.T) {
	names := CapabilityBuiltinNames()
	seen := make(map[string]bool, len(names))
	for _, n := range names {
		if seen[n] {
			t.Errorf("duplicate capability name %q", n)
		}
		seen[n] = true
	}
	for _, name := range []string{"network_ports", "network_wfp", "network_if", "network_route", "network_adapter_detail"} {
		if !seen[name] {
			t.Errorf("CapabilityBuiltinNames missing %q", name)
		}
	}
}
