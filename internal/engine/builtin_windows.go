package engine

import (
	"fmt"

	"github.com/kitsch-9527/winir-toolbox/internal/kernel/etw"
	"go.starlark.net/starlark"
)

// ── windows_trace ─────────────────────────────────────────────────────────────

// starlarkWindowsTrace 启用 Windows Update ETW 跟踪，等待 seconds 秒后停止，
// 产出 ETL 文件（对齐原脚本 Get-WindowsUpdateLog + timeout /t 10 的采集侧语义）。
//
//	windows_trace(output, seconds=10)
//
// 解码由分析机离线完成（tracerpt / WPA），本机不解析 ETL。
func (env *StarlarkEnv) starlarkWindowsTrace(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var output starlark.String
	seconds := int64(10)
	if err := starlark.UnpackArgs("windows_trace", args, kwargs,
		"output", &output,
		"seconds?", &seconds,
	); err != nil {
		return starlark.None, err
	}

	if string(output) == "" {
		return starlark.None, fmt.Errorf("windows_trace: output path required")
	}
	if err := etw.Trace(string(output), int(seconds)); err != nil {
		return starlark.None, fmt.Errorf("windows_trace: %w", err)
	}
	return starlark.String(output), nil
}
