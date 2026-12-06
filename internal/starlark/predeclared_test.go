package starlark

import "testing"

func TestActionBuiltinNames_NoDuplicates(t *testing.T) {
	names := ActionBuiltinNames()
	seen := make(map[string]bool, len(names))
	for _, n := range names {
		if seen[n] {
			t.Errorf("duplicate action builtin name %q", n)
		}
		seen[n] = true
	}
}

func TestFullPredeclaredNameSet_CoversPrimitivesAndActions(t *testing.T) {
	set := FullPredeclaredNameSet()
	for _, n := range LanguagePrimitiveNames() {
		if !set[n] {
			t.Errorf("FullPredeclaredNameSet missing language primitive %q", n)
		}
	}
	for _, n := range ActionBuiltinNames() {
		if !set[n] {
			t.Errorf("FullPredeclaredNameSet missing action builtin %q", n)
		}
	}
}

func TestActionBuiltinCatalog_Exact(t *testing.T) {
	want := []ActionBuiltin{
		{Name: "log_impl"}, {Name: "assert"}, {Name: "time_format"},
		{Name: "re_match"}, {Name: "mkdir_all"}, {Name: "ticks"},
		{Name: "out_csv", EngageOnly: true},
		{Name: "out_json", EngageOnly: true},
		{Name: "out_text", EngageOnly: true},
		{Name: "out_table"}, {Name: "out_csv_stdout"}, {Name: "out_json_stdout"},
		{Name: "finalize_manifest", EngageOnly: true},
		{Name: "version"},
		{Name: "fs_move"}, {Name: "fs_remove"},
		{Name: "exe_dir"}, {Name: "windows_trace"},
		{Name: "cli_command"}, {Name: "cli_flag"}, {Name: "cli_arg"},
		{Name: "cli_add"}, {Name: "cli_handler"}, {Name: "cli_execute"},
		{Name: "cli_env"}, {Name: "cli_repl"},
		{Name: "copy_fileex"}, {Name: "walk_filtered"},
		{Name: "vss_create"}, {Name: "vss_delete"}, {Name: "vss_map"},
		{Name: "vss_list"}, {Name: "disk_free"},
		{Name: "file_read_text"}, {Name: "file_read_bytes"},
		{Name: "file_write_text"}, {Name: "file_write_bytes"},
		{Name: "encoding_decode"}, {Name: "encoding_encode"},
	}
	got := ActionBuiltinCatalog()
	if len(got) != len(want) {
		t.Fatalf("ActionBuiltinCatalog() = %d entries, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("catalog[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestActionBuiltinNames_ProjectsCatalog(t *testing.T) {
	catalog := ActionBuiltinCatalog()
	got := ActionBuiltinNames()
	if len(got) != len(catalog) {
		t.Fatalf("ActionBuiltinNames() = %d names, want %d", len(got), len(catalog))
	}
	for i, a := range catalog {
		if got[i] != a.Name {
			t.Errorf("names[%d] = %q, want %q (catalog projection)", i, got[i], a.Name)
		}
	}
}

func TestActionBuiltinCatalog_NoDuplicateNames(t *testing.T) {
	seen := make(map[string]bool, 27)
	for _, a := range ActionBuiltinCatalog() {
		if seen[a.Name] {
			t.Errorf("duplicate catalog name %q", a.Name)
		}
		seen[a.Name] = true
	}
}

func TestActionBuiltinCatalog_EngageOnlyExact(t *testing.T) {
	engageOnly := map[string]bool{
		"out_csv": true, "out_json": true, "out_text": true,
		"finalize_manifest": true,
	}
	for _, a := range ActionBuiltinCatalog() {
		if a.EngageOnly != engageOnly[a.Name] {
			t.Errorf("catalog name %q EngageOnly=%v, want %v", a.Name, a.EngageOnly, engageOnly[a.Name])
		}
	}
}

func TestEngageOnlyNames_Exact(t *testing.T) {
	// EngageOnlyNames 是「哪些 builtin 需编排侧」的单一投影——恰 4 个，保序，无多余。
	// 与 TestActionBuiltinCatalog_EngageOnlyExact 一致（后者锁名册标志）；本测试把
	// 投影显式锁定，杜绝未来派生漂移。
	want := []string{"out_csv", "out_json", "out_text", "finalize_manifest"}
	got := EngageOnlyNames()
	if len(got) != len(want) {
		t.Fatalf("EngageOnlyNames() = %d names, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("EngageOnlyNames()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestEngageOnlyNames_ProjectedFromCatalog(t *testing.T) {
	// 投影与名册 EngageOnly 标志逐项一致（同 TestActionBuiltinNames_ProjectsCatalog 范式）。
	engage := make(map[string]bool, 4)
	for _, n := range EngageOnlyNames() {
		engage[n] = true
	}
	for _, a := range ActionBuiltinCatalog() {
		if a.EngageOnly != engage[a.Name] {
			t.Errorf("catalog name %q EngageOnly=%v, projection says %v", a.Name, a.EngageOnly, engage[a.Name])
		}
	}
}

func TestActionBuiltinNames_MatchesLegacyLiteralList(t *testing.T) {
	// 旧 ActionBuiltinNames 字面量列表（回收前实现，顺序即契约）。
	legacy := []string{
		"log_impl", "assert", "time_format", "re_match", "mkdir_all", "ticks",
		"out_csv", "out_json", "out_text", "out_table",
		"out_csv_stdout", "out_json_stdout",
		"finalize_manifest",
		"version",
		"fs_move", "fs_remove", "exe_dir", "windows_trace",
		"cli_command", "cli_flag", "cli_arg", "cli_add", "cli_handler", "cli_execute",
		"cli_env",
		"cli_repl",
		"copy_fileex", "walk_filtered",
		"vss_create", "vss_delete", "vss_map",
		"vss_list", "disk_free",
		"file_read_text", "file_read_bytes",
		"file_write_text", "file_write_bytes",
		"encoding_decode", "encoding_encode",
	}
	got := ActionBuiltinNames()
	if len(got) != len(legacy) {
		t.Fatalf("ActionBuiltinNames() = %d names, want %d (legacy list)", len(got), len(legacy))
	}
	for i := range legacy {
		if got[i] != legacy[i] {
			t.Errorf("names[%d] = %q, want %q (legacy order)", i, got[i], legacy[i])
		}
	}
}

func TestActionBuiltinCatalog_NoOverlapWithLanguagePrimitives(t *testing.T) {
	prims := make(map[string]bool, len(LanguagePrimitiveNames()))
	for _, n := range LanguagePrimitiveNames() {
		prims[n] = true
	}
	for _, a := range ActionBuiltinCatalog() {
		if prims[a.Name] {
			t.Errorf("catalog name %q overlaps language primitive", a.Name)
		}
	}
}
