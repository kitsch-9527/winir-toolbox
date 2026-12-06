package etw

import (
	"os"
	"os/exec"
	"testing"
)

// TestTraceReal 在提权环境验证 Trace 能产出可离线解码的 .etl 文件。
// 非提权时 StartTrace 返回 ACCESS_DENIED —— 跳过（该分支在 playbook 顶层有
// sec.elevation 检查，采集流程不会走到）。
func TestTraceReal(t *testing.T) {
	// 非管理员跳过（net session 探测）
	if err := exec.Command("net", "session").Run(); err != nil {
		t.Skipf("not elevated, skipping real ETW capture")
	}

	dir := t.TempDir()
	out := dir + "\\wu.etl"
	if err := Trace(out, 1); err != nil {
		t.Fatalf("Trace: %v", err)
	}
	st, err := os.Stat(out)
	if err != nil {
		t.Fatalf("etl 文件未生成: %v", err)
	}
	if st.Size() <= 0 {
		t.Fatalf("etl 文件为空: %d bytes", st.Size())
	}
}
