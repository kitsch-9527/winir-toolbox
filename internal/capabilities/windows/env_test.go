package windows

import (
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"golang.org/x/sys/windows"
)

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestEnvExpand_MissingStr(t *testing.T) {
	_, err := EnvExpand(thread(), nil, starlark.Tuple{}, nil)
	if err == nil {
		t.Fatal("expected error for missing 'str' param")
	}
	if err != nil && !strings.Contains(err.Error(), "env_expand") {
		t.Errorf("error %q missing 'env_expand' prefix", err)
	}
}

// ── 行为（真实环境变量展开）────────────────────────────────────────────────

func TestEnvExpand_ExpandsSystemRoot(t *testing.T) {
	v, err := EnvExpand(thread(), nil, starlark.Tuple{starlark.String("%SystemRoot%")}, nil)
	if err != nil {
		t.Fatalf("EnvExpand(%%SystemRoot%%): %v", err)
	}
	s, ok := starlark.AsString(v)
	if !ok || s == "" {
		t.Fatalf("result = %v, want non-empty string", v)
	}
	if !strings.Contains(s, `\Windows`) && !strings.Contains(s, `\WINNT`) {
		t.Errorf("expanded %%SystemRoot%% = %q, want path containing \\Windows or \\WINNT", s)
	}
	if strings.Contains(s, "%") {
		t.Errorf("expanded %%SystemRoot%% = %q, still contains %% (unexpanded)", s)
	}
}

func TestEnvExpand_UndefinedPassthrough(t *testing.T) {
	const unset = "%DEFINITELY_UNSET_VAR_12345%"
	v, err := EnvExpand(thread(), nil, starlark.Tuple{starlark.String(unset)}, nil)
	if err != nil {
		t.Fatalf("EnvExpand(undefined): %v", err)
	}
	if s, ok := starlark.AsString(v); !ok || s != unset {
		t.Errorf("undefined env = %v, want unchanged %q", v, unset)
	}
}

func TestEnvExpand_NoPercentUnchanged(t *testing.T) {
	const plain = `C:\foo\bar.txt`
	v, err := EnvExpand(thread(), nil, starlark.Tuple{starlark.String(plain)}, nil)
	if err != nil {
		t.Fatalf("EnvExpand(plain): %v", err)
	}
	if s, ok := starlark.AsString(v); !ok || s != plain {
		t.Errorf("plain string = %v, want unchanged %q", v, plain)
	}
}

func TestEnvExpand_KeywordStr(t *testing.T) {
	v, err := EnvExpand(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("str"), starlark.String("%SystemRoot%")},
	})
	if err != nil {
		t.Fatalf("EnvExpand(str=%%SystemRoot%%): %v", err)
	}
	if s, ok := starlark.AsString(v); !ok || s == "" {
		t.Fatalf("keyword result = %v, want non-empty string", v)
	}
}

// ── WoW64 修正：32 位进程里 %PROGRAMFILES% 指向 (x86)，需用 %ProgramW6432% 的
// 64 位路径（x64 系统）；32 位系统无 ProgramW6432 → 原样走原展开 ──────────

func TestRewriteProgramFiles64_OnX64(t *testing.T) {
	prog64, _ := windows.Getenv("ProgramW6432")
	if prog64 == "" {
		t.Skip("not on x64 Windows (no ProgramW6432)")
	}
	got := rewriteProgramFiles64(`"%PROGRAMFILES%\Windows Media Player\wmpnetwk.exe"`)
	if strings.Contains(got, "%") {
		t.Errorf("rewrite left %%var%%: %q", got)
	}
	if strings.Contains(got, `(x86)`) {
		t.Errorf("rewrite should not contain (x86), got %q", got)
	}
	if !strings.Contains(got, prog64) {
		t.Errorf("rewrite %q does not contain 64-bit ProgramW6432 %q", got, prog64)
	}
}

func TestRewriteProgramFiles64_CaseInsensitive(t *testing.T) {
	prog64, _ := windows.Getenv("ProgramW6432")
	if prog64 == "" {
		t.Skip("not on x64 Windows")
	}
	// 混合大小写也应替换
	got := rewriteProgramFiles64(`%ProgramFiles%\x`)
	if !strings.Contains(got, prog64) {
		t.Errorf("lowercase-ish %%ProgramFiles%% not rewritten: %q", got)
	}
	// 未定义变量原样
	got2 := rewriteProgramFiles64(`%OTHER_VAR%\x`)
	if got2 != `%OTHER_VAR%\x` {
		t.Errorf("unrelated var changed: %q", got2)
	}
}
