package reg

import (
	"testing"

	"golang.org/x/sys/windows"
)

// TestNeedWow64Key 验证 NeedWow64Key 不 panic 且与 IsWow64Process 直查结果一致。
//
// 回归目标：精简 XP（pre-SP2）/Win2000 无 IsWow64Process 导出时，x/sys 的
// IsWow64Process 走 LazyProc.Addr() → mustFind() 会 panic（而非返回 error），
// 导致 reg.query / reg.export 调用链上的采集进程闪退。修复后经 recover 兜底
// 返回 false。本机 API 存在时还需与直查一致，防止 recover 误吞真实结果。
func TestNeedWow64Key(t *testing.T) {
	got := NeedWow64Key() // 不 panic 即通过（回归目标）

	var want bool
	if err := windows.IsWow64Process(windows.CurrentProcess(), &want); err != nil {
		t.Logf("IsWow64Process unavailable, consistency check skipped: %v", err)
		return
	}
	if got != want {
		t.Errorf("NeedWow64Key() = %v, want %v (IsWow64Process)", got, want)
	}
}
