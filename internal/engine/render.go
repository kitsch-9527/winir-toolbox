package engine

import (
	"errors"
	"fmt"
	"strings"

	"github.com/kitsch-9527/winir-toolbox/internal/stdio"
	"go.starlark.net/starlark"
)

// AsStructured 经 errors.As 遍历包装链（EvalError.cause + loader exec %w）恢复
// *StructuredError。链有多层包装（runEntry → loader execCanonical %w → EvalError），
// 勿用 errors.Is 或直接类型断言。
func AsStructured(err error) (*StructuredError, bool) {
	var se *StructuredError
	if errors.As(err, &se) {
		return se, true
	}
	return nil, false
}

// ExitCodeForKind 把错误 kind 映射为进程退出码（Termination 表）：
// usage→2（clap 惯例）/ perm→3（项目自定义）/ runtime→1（Termination 默认）；
// 未知或空 kind 兜底 1。
func ExitCodeForKind(kind string) int {
	switch kind {
	case "usage":
		return 2
	case "perm":
		return 3
	default:
		return 1
	}
}

// ExitCodeForError 由错误链恢复退出码：结构化错误取 kind→ExitCodeForKind；
// 非结构化错误恒 1（保留现行为）。
func ExitCodeForError(err error) int {
	if se, ok := AsStructured(err); ok {
		return ExitCodeForKind(se.Kind)
	}
	return 1
}

// stackFrames 抽取 EvalError.CallStack 的作者 + @std 帧（滤 Go builtin / 引擎内部帧，
// 即 Position 文件名非 star 源的 <builtin>/<invalid> 帧），innermost 在前，每帧
// " at file:line in fn"（与既有错误渲染格式对齐）。
func stackFrames(err *starlark.EvalError) []string {
	frames := []string{}
	stack := err.CallStack // outermost first；渲染 innermost 在前
	for i := len(stack) - 1; i >= 0; i-- {
		fr := stack[i]
		name := fr.Pos.Filename()
		if name == "" || name == "<builtin>" || name == "<invalid>" {
			continue
		}
		frames = append(frames, fmt.Sprintf("  at %s:%d in %s", name, fr.Pos.Line, fr.Name))
	}
	return frames
}

// RenderErrorString 渲染错误为终端文本：
// 结构化 → 首行 se.Error()（FAIL[CODE] k=v）+ 堆栈（at 帧）；非结构化 → err.Error()
// （保留现行为，不加 FAIL 前缀）。
func RenderErrorString(err error) string {
	if se, ok := AsStructured(err); ok {
		var b strings.Builder
		b.WriteString(se.Error())
		var ee *starlark.EvalError
		if errors.As(err, &ee) {
			for _, fr := range stackFrames(ee) {
				b.WriteString("\n")
				b.WriteString(fr)
			}
		}
		return b.String()
	}
	return err.Error()
}

// RenderError 打印错误到 stderr（编码感知）并返回进程退出码（kind→exit）。
// 三入口（toolbox-run runCLI / engage ExecuteEngage / auto runAutoMode）共用，
// 渲染格式唯一定义点。
func RenderError(err error) int {
	_ = stdio.ErrFln(stdio.Enc(stdio.Encoding), "%s", RenderErrorString(err))
	return ExitCodeForError(err)
}
