package fs

import (
	"context"
	"testing"
	"time"
)

// TestRunVSSAdmin_TimeoutKillsHangingCommand verifies runVSSAdmin's timeout
// protection on a hanging command via the injectable vssAdminExec seam
// (无人监督现场：vssadmin 僵死 → 超时返回错误而非无限阻塞).
// 2026-08-16 起不 spawn 真实 vssadmin create shadow——本机既被杀软 AV/EDR 拦截（创建操作系统
// 数据库镜像规则）又会挂起 30s；注入假挂起命令验证同一超时路径，更快且零告警。
func TestRunVSSAdmin_TimeoutKillsHangingCommand(t *testing.T) {
	orig := vssAdminExec
	vssAdminExec = func(ctx context.Context, args ...string) (string, error) {
		<-ctx.Done() // 模拟 vssadmin 僵死：等超时取消
		return "", ctx.Err()
	}
	defer func() { vssAdminExec = orig }()
	start := time.Now()
	_, err := runVSSAdminWithTimeout("create shadow /for=C:", 2*time.Second)
	elapsed := time.Since(start)
	if err == nil {
		t.Fatalf("expected timeout error for hanging command, got nil")
	}
	// 超时保护应让挂起命令在 ~2s 返回（允许余量）；若 >5s 说明超时未生效（会无限等）。
	if elapsed > 5*time.Second {
		t.Fatalf("runVSSAdminWithTimeout should abort at ~2s (timeout), took %v", elapsed)
	}
}

// TestRunVSSAdmin_UnknownCommand verifies an unknown subcommand fails fast.
func TestRunVSSAdmin_UnknownCommand(t *testing.T) {
	start := time.Now()
	_, err := runVSSAdmin("definitely-not-a-real-command")
	elapsed := time.Since(start)
	if err == nil {
		t.Fatalf("expected error for unknown command, got nil")
	}
	if elapsed > 5*time.Second {
		t.Fatalf("runVSSAdmin unknown-command should fail fast, took %v", elapsed)
	}
}

// TestRunVSSAdmin_ListShadowsNoHang verifies vssadmin list shadows (used by
// vss_map/lookupShadowDevice) returns promptly even when VSS env is limited.
// 本机 vssadmin list shadows 可用——应正常返回不挂起。
func TestRunVSSAdmin_ListShadowsNoHang(t *testing.T) {
	start := time.Now()
	_, err := runVSSAdmin("list shadows")
	elapsed := time.Since(start)
	// The no-hang assertion holds even when VSS is unavailable: a hung
	// vssadmin would exceed the bound before returning an error.
	if elapsed > 10*time.Second {
		t.Fatalf("vssadmin list shadows should return promptly, took %v", elapsed)
	}
	if err != nil {
		t.Skipf("vssadmin list shadows unavailable in this environment: %v", err)
	}
}
