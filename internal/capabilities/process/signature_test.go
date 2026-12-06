package process

import (
	"os"
	"strings"
	"testing"

	coreps "github.com/kitsch-9527/winir-toolbox/internal/process"
	"go.starlark.net/starlark"
)

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestProcessSignature_MissingPID(t *testing.T) {
	_, err := ProcessSignature(thread(), nil, starlark.Tuple{}, nil)
	if err == nil {
		t.Error("expected error for missing 'pid' param")
	}
	if err != nil && !strings.Contains(err.Error(), "process_signature") {
		t.Errorf("error %q missing 'process_signature' prefix", err)
	}
}

// ── 行为（真实系统查询）──────────────────────────────────────────────────

func TestProcessSignature_CurrentProcess(t *testing.T) {
	cache := coreps.NewProcessCache()
	pid := uint32(os.Getpid())
	cp := cache.Get(pid)
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	cp.Basic.Path = exe

	info := collectSignature(cache, pid)
	if info.Err != "" {
		t.Fatalf("unexpected error: %s", info.Err)
	}
	if info.Path != exe {
		t.Errorf("Path = %q, want %q", info.Path, exe)
	}
	if info.SHA1 == "" {
		t.Error("expected non-empty SHA1")
	}
	t.Logf("Signature: path=%q sha1=%q signer=%q valid=%v ts=%q",
		info.Path, info.SHA1, info.Signer, info.IsValid, info.TimeStamp)
}

func TestProcessSignature_NoPath(t *testing.T) {
	cache := coreps.NewProcessCache()
	pid := uint32(os.Getpid())
	_ = cache.Get(pid) // 快照填充身份，但 Path 为空

	info := collectSignature(cache, pid)
	if info.Err == "" {
		t.Error("expected error for missing path")
	}
}
