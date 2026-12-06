package windows

import (
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

func TestIndirectString_PassthroughNonAt(t *testing.T) {
	for _, s := range []string{"", "Windows Update", "c:\\plain"} {
		v, err := IndirectString(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
			{starlark.String("value"), starlark.String(s)},
		})
		if err != nil {
			t.Fatalf("IndirectString(%q): %v", s, err)
		}
		if got := string(v.(starlark.String)); got != s {
			t.Errorf("IndirectString(%q) = %q, want passthrough", s, got)
		}
	}
}

// 全路径间接串（服务显示名常见形态）：@%SystemRoot%\system32\<dll>,-resID 应解析为本地化名。
func TestIndirectString_FullPathWithEnv(t *testing.T) {
	v, err := IndirectString(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("value"), starlark.String("@%SystemRoot%\\system32\\AxInstSV.dll,-103")},
	})
	if err != nil {
		t.Fatalf("IndirectString: %v", err)
	}
	got := string(v.(starlark.String))
	if got == "" || strings.HasPrefix(got, "@") {
		t.Errorf("full-path indirect string not resolved: %q", got)
	}
	t.Logf("resolved = %q", got)
}

// 裸 DLL 名间接串（AppMgmt 显示名 @appmgmts.dll,-3250）：SHLoadIndirectString 可能无法
// 解析裸名（无完整路径）。该用例记录当前行为——解析失败保原样（证据不丢）。
func TestIndirectString_BareDllName(t *testing.T) {
	v, err := IndirectString(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("value"), starlark.String("@appmgmts.dll,-3250")},
	})
	if err != nil {
		t.Fatalf("IndirectString: %v", err)
	}
	got := string(v.(starlark.String))
	t.Logf("bare-name resolved = %q", got)
	if got == "" {
		t.Error("empty result should not happen (passthrough on failure)")
	}
}
