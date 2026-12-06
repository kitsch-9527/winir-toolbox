package starlark

import (
	"reflect"
	"testing"
)

func TestParseLabel_StdFlat(t *testing.T) {
	l, err := ParseLabel("@std:reg", "")
	if err != nil {
		t.Fatalf("ParseLabel(@std:reg) failed: %v", err)
	}
	if l.Repo != "@std" || l.Path != "" || l.Flat != "reg" {
		t.Errorf("got %+v, want {Repo:@std Path: Flat:reg}", l)
	}
}

func TestParseLabel_RepoPath(t *testing.T) {
	l, err := ParseLabel("@std//lib/reg.star", "")
	if err != nil {
		t.Fatalf("ParseLabel(@std//lib/reg.star) failed: %v", err)
	}
	if l.Repo != "@std" || l.Path != "lib/reg.star" || l.Flat != "" {
		t.Errorf("got %+v, want {Repo:@std Path:lib/reg.star Flat:}", l)
	}
}

func TestParseLabel_ProjectAbs(t *testing.T) {
	l, err := ParseLabel("//helpers/data.star", "")
	if err != nil {
		t.Fatalf("ParseLabel(//helpers/data.star) failed: %v", err)
	}
	if l.Repo != "" || l.Path != "helpers/data.star" || l.Flat != "" {
		t.Errorf("got %+v, want {Repo: Path:helpers/data.star Flat:}", l)
	}
}

func TestParseLabel_Relative(t *testing.T) {
	l, err := ParseLabel(":sibling.star", "helpers")
	if err != nil {
		t.Fatalf("ParseLabel(:sibling.star, helpers) failed: %v", err)
	}
	if l.Repo != "" || l.Path != "helpers/sibling.star" || l.Flat != "" {
		t.Errorf("got %+v, want {Repo: Path:helpers/sibling.star Flat:}", l)
	}
}

func TestParseLabel_RelativeRoot(t *testing.T) {
	l, err := ParseLabel(":main.star", "")
	if err != nil {
		t.Fatalf("ParseLabel(:main.star, \"\") failed: %v", err)
	}
	if l.Path != "main.star" {
		t.Errorf("got Path %q, want %q", l.Path, "main.star")
	}
}

func TestParseLabel_RejectDotDot(t *testing.T) {
	cases := []struct {
		label       string
		importerDir string
	}{
		{"//../etc/passwd.star", ""},
		{"//lib/../../reg.star", ""},
		{"@std//lib/../../reg.star", ""},
		{":../sibling.star", "helpers"},
		{":./sibling.star", "helpers"},
	}
	for _, c := range cases {
		if _, err := ParseLabel(c.label, c.importerDir); err == nil {
			t.Errorf("ParseLabel(%q) expected error, got nil", c.label)
		}
	}
}

func TestParseLabel_RejectUnknownRepo(t *testing.T) {
	cases := []string{"@foo:reg", "@stdlib:reg", "@:reg"}
	for _, c := range cases {
		if _, err := ParseLabel(c, ""); err == nil {
			t.Errorf("ParseLabel(%q) expected error, got nil", c)
		}
	}
}

func TestParseLabel_RejectBareName(t *testing.T) {
	cases := []string{"reg.star", "lib/reg.star", "reg", "std:reg"}
	for _, c := range cases {
		if _, err := ParseLabel(c, ""); err == nil {
			t.Errorf("ParseLabel(%q) expected error (bare module name not allowed), got nil", c)
		}
	}
}

func TestParseLabel_RejectFlatExtension(t *testing.T) {
	// 平铺形式严格拒绝扩展名（+ grill-me 决策）
	if _, err := ParseLabel("@std:reg.star", ""); err == nil {
		t.Error("ParseLabel(@std:reg.star) expected error (flat form has no extension)")
	}
}

func TestLabel_StdlibCandidates(t *testing.T) {
	l, err := ParseLabel("@std:reg", "")
	if err != nil {
		t.Fatalf("ParseLabel(@std:reg) failed: %v", err)
	}
	got, err := l.StdlibCandidates()
	if err != nil {
		t.Fatalf("StdlibCandidates failed: %v", err)
	}
	want := []string{"lib/reg.star", "tools/reg.star"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestLabel_StdlibCandidates_NotFlat(t *testing.T) {
	l, err := ParseLabel("//helpers/data.star", "")
	if err != nil {
		t.Fatalf("ParseLabel(//helpers/data.star) failed: %v", err)
	}
	if _, err := l.StdlibCandidates(); err == nil {
		t.Error("StdlibCandidates on non-flat label expected error, got nil")
	}
}

func TestParseLabel_OfficialFlat(t *testing.T) {
	l, err := ParseLabel("@lib:collect", "")
	if err != nil {
		t.Fatalf("ParseLabel(@lib:collect) failed: %v", err)
	}
	if l.Repo != "@lib" || l.Flat != "collect" || l.Path != "" {
		t.Errorf("got %+v, want {Repo:@lib Flat:collect}", l)
	}
}

func TestLabel_OfficialCandidates(t *testing.T) {
	l, err := ParseLabel("@lib:collect", "")
	if err != nil {
		t.Fatalf("ParseLabel(@lib:collect) failed: %v", err)
	}
	got, err := l.OfficialCandidates()
	if err != nil {
		t.Fatalf("OfficialCandidates failed: %v", err)
	}
	want := []string{"official/collect.star"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestParseLabel_UnknownRepoRejected(t *testing.T) {
	// @lib 之外的第三方 repo 名仍拒绝（@std/@lib 双收）
	if _, err := ParseLabel("@foo:reg", ""); err == nil {
		t.Error("ParseLabel(@foo:reg) expected error, got nil")
	}
}
