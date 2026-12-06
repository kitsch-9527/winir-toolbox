package capabilities

import "testing"

// ── 注册表：system/sec/svc/driver 域 + CapabilityBuiltinNames 并入 ──
// 各域 XxxBuiltins() 已折叠进单一声明切片 allBuiltinDefs，域级测试
// 改为断言该域名字在 AllBuiltinDefs 中按序连续出现且 Fn 非 nil——单一事实源派生。

// checkDomainDefs 断言 names 作为一段连续子序列按顺序出现在 AllBuiltinDefs 中，且 Fn 非 nil。
// 取代已折叠的各域 XxxBuiltins() 表（单一声明切片是唯一事实来源）。
func checkDomainDefs(t *testing.T, names ...string) {
	t.Helper()
	defs := AllBuiltinDefs()
	for i := 0; i+len(names) <= len(defs); i++ {
		match := true
		for j, n := range names {
			if defs[i+j].Name != n {
				match = false
				break
			}
		}
		if match {
			for _, d := range defs[i : i+len(names)] {
				if d.Fn == nil {
					t.Errorf("def %q has nil Fn", d.Name)
				}
			}
			return
		}
	}
	t.Errorf("domain names %v not found contiguously in order in AllBuiltinDefs", names)
}

func TestSystemBuiltins(t *testing.T) {
	checkDomainDefs(t, "system_info", "system_hardware")
}

func TestSecBuiltins(t *testing.T) {
	checkDomainDefs(t, "sec_elevation")
}

func TestSvcBuiltins(t *testing.T) {
	checkDomainDefs(t, "svc_list")
}

func TestDriverBuiltins(t *testing.T) {
	checkDomainDefs(t, "driver_list")
}

func TestCapabilityBuiltinNames_IncludesDomains(t *testing.T) {
	names := CapabilityBuiltinNames()
	seen := make(map[string]bool, len(names))
	for _, n := range names {
		if seen[n] {
			t.Errorf("duplicate capability name %q", n)
		}
		seen[n] = true
	}
	for _, name := range []string{
		"system_info", "system_hardware", // system 域
		"sec_elevation", // sec 域
		"svc_list",      // svc 域
		"driver_list",   // driver 域
	} {
		if !seen[name] {
			t.Errorf("CapabilityBuiltinNames missing %q", name)
		}
	}
}

// ── ：AllBuiltinDefs 单连表 + CapabilityBuiltinNames 投影（builtin-catalog 收拢） ──

// TestAllBuiltinDefs_MatchesCapabilityBuiltinNames 断言 AllBuiltinDefs 与
// CapabilityBuiltinNames 是同一有序名字集（投影关系）：同长、同序、无重名、Fn 非 nil。
func TestAllBuiltinDefs_MatchesCapabilityBuiltinNames(t *testing.T) {
	defs := AllBuiltinDefs()
	names := CapabilityBuiltinNames()
	if len(defs) != len(names) {
		t.Fatalf("AllBuiltinDefs() = %d defs, CapabilityBuiltinNames() = %d names", len(defs), len(names))
	}
	seen := make(map[string]bool, len(defs))
	for i, d := range defs {
		if d.Name != names[i] {
			t.Errorf("defs[%d].Name = %q, want %q (same order)", i, d.Name, names[i])
		}
		if seen[d.Name] {
			t.Errorf("duplicate def name %q", d.Name)
		}
		seen[d.Name] = true
		if d.Fn == nil {
			t.Errorf("defs[%d] %q has nil Fn", i, d.Name)
		}
	}
}

// TestAllBuiltinDefs_AtLeast39CoveringAllDomains 断言 AllBuiltinDefs 至少 39 个，
// 且 18 域每域代表名都在（防新域漏并入）。
func TestAllBuiltinDefs_AtLeast39CoveringAllDomains(t *testing.T) {
	defs := AllBuiltinDefs()
	if len(defs) < 39 {
		t.Errorf("AllBuiltinDefs() = %d defs, want >= 39", len(defs))
	}
	seen := make(map[string]bool, len(defs))
	for _, d := range defs {
		if seen[d.Name] {
			t.Errorf("duplicate def name %q", d.Name)
		}
		seen[d.Name] = true
	}
	for _, name := range []string{
		"registry_query",  // registry 域
		"dns_cache",       // dns 域
		"os_info",         // os 域
		"filesystem_list", // filesystem 域
		"process_list",    // process 域
		"network_ports",   // network 域
		"event_export",    // event 域
		"system_info",     // system 域
		"sec_elevation",   // sec 域
		"svc_list",        // svc 域
		"driver_list",     // driver 域
		"wmi_query",       // wmi 域
		"command_run",     // command 域
		"file_info",       // file 域
		"json_read",       // json 域
		"windows_path",    // windows 域
		"zip_pack",        // zip 域
		"task_list",       // task 域
	} {
		if !seen[name] {
			t.Errorf("AllBuiltinDefs missing %q (domain representative)", name)
		}
	}
}
