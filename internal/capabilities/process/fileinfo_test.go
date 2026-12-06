package process

import (
	"os"
	"strings"
	"testing"

	coreps "github.com/kitsch-9527/winir-toolbox/internal/process"
	"go.starlark.net/starlark"
)

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestProcessFileInfo_MissingPID(t *testing.T) {
	_, err := ProcessFileInfo(thread(), nil, starlark.Tuple{}, nil)
	if err == nil {
		t.Error("expected error for missing 'pid' param")
	}
	if err != nil && !strings.Contains(err.Error(), "process_fileinfo") {
		t.Errorf("error %q missing 'process_fileinfo' prefix", err)
	}
}

// ── 行为（真实系统查询）──────────────────────────────────────────────────

func TestProcessFileInfo_CurrentProcess(t *testing.T) {
	cache := coreps.NewProcessCache()
	pid := uint32(os.Getpid())
	cp := cache.Get(pid) // 快照填充身份（含 CreateTimeRaw，供 PID 回绕校验）
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	cp.Basic.Path = exe

	info := collectFileInfo(cache, pid)
	if info.Err != "" {
		t.Fatalf("unexpected error: %s", info.Err)
	}
	if info.Path != exe {
		t.Errorf("Path = %q, want %q", info.Path, exe)
	}
	if info.Size <= 0 {
		t.Error("expected non-zero file size")
	}
	t.Logf("FileInfo: path=%q size=%d version=%q company=%q desc=%q",
		info.Path, info.Size, info.Version, info.Company, info.Description)
}

func TestProcessFileInfo_NoPath(t *testing.T) {
	cache := coreps.NewProcessCache()
	pid := uint32(os.Getpid())
	cp := cache.Get(pid)
	cp.Basic.Path = "" // 模拟缺失路径

	info := collectFileInfo(cache, pid)
	if info.Err == "" {
		t.Error("expected error for missing path")
	}
}
