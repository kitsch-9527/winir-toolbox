package capabilities

import "testing"

// ── 注册表：wmi/command/file/json/windows/zip/task 域 + CapabilityBuiltinNames 并入 ──
// 各域 XxxBuiltins() 已折叠进单一声明切片 allBuiltinDefs，域级测试
// 改为断言该域名字在 AllBuiltinDefs 中按序连续出现且 Fn 非 nil——单一事实源派生。

func TestWmiBuiltins(t *testing.T) {
	checkDomainDefs(t, "wmi_query")
}

func TestCommandBuiltins(t *testing.T) {
	checkDomainDefs(t, "command_run")
}

func TestFileBuiltins(t *testing.T) {
	// file_read 已退役（io+copy 重设计：语义并入 @std:file.read_text，孤儿补注册移除）。
	checkDomainDefs(t, "file_info", "file_hash", "file_signature", "file_icon", "file_link_target")
}

func TestJsonBuiltins(t *testing.T) {
	checkDomainDefs(t, "json_read", "json_query", "json_has")
}

func TestWindowsBuiltins(t *testing.T) {
	checkDomainDefs(t, "windows_path", "env_expand", "windows_indirect_string")
}

func TestZipBuiltins(t *testing.T) {
	checkDomainDefs(t, "zip_pack")
}

func TestTaskBuiltins(t *testing.T) {
	checkDomainDefs(t, "task_list")
}

func TestCapabilityBuiltinNames_IncludesT47Domains(t *testing.T) {
	names := CapabilityBuiltinNames()
	seen := make(map[string]bool, len(names))
	for _, n := range names {
		if seen[n] {
			t.Errorf("duplicate capability name %q", n)
		}
		seen[n] = true
	}
	for _, name := range []string{
		"wmi_query",                                             // wmi 域
		"command_run",                                           // command 域
		"file_info", "file_hash", "file_signature", "file_icon", // file 域
		"json_read",    // json 域
		"windows_path", // windows 域
		"zip_pack",     // zip 域
		"task_list",    // task 域（孤儿补注册）
	} {
		if !seen[name] {
			t.Errorf("CapabilityBuiltinNames missing %q", name)
		}
	}
}
