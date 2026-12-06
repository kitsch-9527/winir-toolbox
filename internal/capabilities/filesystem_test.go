package capabilities

import "testing"

// ── 注册表：filesystem 域 + CapabilityBuiltinNames 并入 ─────────────────
// FilesystemBuiltins() 已折叠进单一声明切片 allBuiltinDefs，域级测试
// 改为断言该域名字在 AllBuiltinDefs 中按序连续出现且 Fn 非 nil。

func TestFilesystemBuiltins(t *testing.T) {
	// filesystem_copy 已退役（io+copy 重设计：fs.copy → @lib:copy，迁移后表移除）。
	checkDomainDefs(t, "filesystem_list", "filesystem_tree", "filesystem_find")
}

func TestCapabilityBuiltinNames_IncludesFilesystem(t *testing.T) {
	names := CapabilityBuiltinNames()
	seen := make(map[string]bool, len(names))
	for _, n := range names {
		if seen[n] {
			t.Errorf("duplicate capability name %q", n)
		}
		seen[n] = true
	}
	for _, name := range []string{"filesystem_list", "filesystem_tree", "filesystem_find"} {
		if !seen[name] {
			t.Errorf("CapabilityBuiltinNames missing %q", name)
		}
	}
}
