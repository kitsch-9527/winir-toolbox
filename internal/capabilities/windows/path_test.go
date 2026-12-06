package windows

import (
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"golang.org/x/sys/windows"
)

func thread() *starlark.Thread { return &starlark.Thread{Name: "test"} }

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestWindowsPath_MissingFolder(t *testing.T) {
	_, err := WindowsPath(thread(), nil, starlark.Tuple{}, nil)
	if err == nil {
		t.Fatal("expected error for missing 'folder' param")
	}
	if err != nil && !strings.Contains(err.Error(), "windows_path") {
		t.Errorf("error %q missing 'windows_path' prefix", err)
	}
}

func TestWindowsPath_InvalidFolder(t *testing.T) {
	_, err := WindowsPath(thread(), nil, starlark.Tuple{starlark.String("NonexistentFolder123")}, nil)
	if err == nil {
		t.Fatal("expected error for invalid folder name")
	}
}

// ── 行为（真实 Known Folder 查询）──────────────────────────────────────────

func TestWindowsPath_Desktop(t *testing.T) {
	v, err := WindowsPath(thread(), nil, starlark.Tuple{starlark.String("Desktop")}, nil)
	if err != nil {
		t.Fatalf("WindowsPath(Desktop): %v", err)
	}
	if s, ok := starlark.AsString(v); !ok || s == "" {
		t.Fatalf("Desktop path = %v, want non-empty string", v)
	}
}

func TestWindowsPath_AppData(t *testing.T) {
	v, err := WindowsPath(thread(), nil, starlark.Tuple{starlark.String("AppData")}, nil)
	if err != nil {
		t.Fatalf("WindowsPath(AppData): %v", err)
	}
	if s, ok := starlark.AsString(v); !ok || s == "" {
		t.Fatalf("AppData path = %v, want non-empty string", v)
	}
}

func TestWindowsPath_KeywordFolder(t *testing.T) {
	// lib/windows.star 包装后 keyword 与 positional 等价（_windows_path(folder, **kw)）。
	v, err := WindowsPath(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("folder"), starlark.String("ProgramData")},
	})
	if err != nil {
		t.Fatalf("WindowsPath(folder=ProgramData): %v", err)
	}
	if s, ok := starlark.AsString(v); !ok || s == "" {
		t.Fatalf("ProgramData path = %v, want non-empty string", v)
	}
}

// ── XP CSIDL 回退（resolveViaCSIDL）────────────────────────────────────────

// TestResolveViaCSIDL_Mapped：每个有 CSIDL 的文件夹直接跑通 SHGetFolderPathW 回退
// syscall（Win11 上该 API 仍可用，回退本体可单测；不可达的只是「路由到回退」的
// XP 分支）。并与 KnownFolderPath 值对齐，钉死 CSIDL 映射不错值。
func TestResolveViaCSIDL_Mapped(t *testing.T) {
	for folder := range folderCSIDL {
		got, err := resolveViaCSIDL(folder)
		if err != nil {
			t.Errorf("resolveViaCSIDL(%q): %v", folder, err)
			continue
		}
		if got == "" {
			t.Errorf("resolveViaCSIDL(%q) = empty", folder)
			continue
		}
		// XP 上 KnownFolderPath 会 panic，跳过比较；Vista+ 上应对齐。
		if knownFolderPathAvailable() {
			want, err := windows.KnownFolderPath(knownFolders[folder], 0)
			if err == nil && want != got {
				t.Errorf("resolveViaCSIDL(%q) = %q, KnownFolderPath = %q (mismatch)", folder, got, want)
			}
		}
	}
}

// TestResolveViaCSIDL_NoXPEquivalent：Vista+ 文件夹（Downloads/Public）明确报错而非静默。
func TestResolveViaCSIDL_NoXPEquivalent(t *testing.T) {
	for _, folder := range []string{"Downloads", "Public"} {
		_, err := resolveViaCSIDL(folder)
		if err == nil {
			t.Errorf("resolveViaCSIDL(%q) expected error (no CSIDL)", folder)
			continue
		}
		if !strings.Contains(err.Error(), "no XP (CSIDL) equivalent") {
			t.Errorf("resolveViaCSIDL(%q) error = %v, want 'no XP (CSIDL) equivalent'", folder, err)
		}
	}
}

// TestFolderCSIDL_Coverage：knownFolders 每个条目要么有 CSIDL、要么在「无 XP 等价」
// 白名单——新增已知文件夹时必须显式决定 XP 行为（防漏）。
func TestFolderCSIDL_Coverage(t *testing.T) {
	noXP := map[string]bool{"Downloads": true, "Public": true}
	for folder := range knownFolders {
		if _, ok := folderCSIDL[folder]; ok {
			continue
		}
		if !noXP[folder] {
			t.Errorf("knownFolders[%q] 无 CSIDL 且不在 noXP 白名单", folder)
		}
	}
	for folder := range folderCSIDL {
		if _, ok := knownFolders[folder]; !ok {
			t.Errorf("folderCSIDL[%q] 不在 knownFolders", folder)
		}
	}
}
