package engine

import (
	"errors"
	"fmt"
	"log"
	"os"
	"regexp"
	"runtime/debug"
	"time"

	"go.starlark.net/starlark"
)

// ── attempt ───────────────────────────────────────────────────────────────────

// starlarkAttempt wraps a Starlark function call and returns (ok, result).
// 除普通错误外，还捕获被调函数抛出的 Go panic（如 XP 上缺失 API 导致
// LazyProc.Call panic），转为 (False, {code,kind,params}) 与错误同形，
// 避免整个采集进程闪退。失败路径经 attemptErrorValue 结构穿透。
func (env *StarlarkEnv) starlarkAttempt(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (v starlark.Value, err error) {
	if len(args) == 0 {
		return starlark.None, fmt.Errorf("attempt: missing function argument")
	}
	callable, ok := args[0].(starlark.Callable)
	if !ok {
		return starlark.None, fmt.Errorf(
			"attempt: first argument must be callable, got %s", args[0].Type(),
		)
	}
	callArgs := args[1:]

	defer func() {
		if r := recover(); r != nil {
			log.Printf("attempt: recovered panic: %v\n%s", r, debug.Stack())
			v = starlark.Tuple{starlark.Bool(false), structuredToDict(
				NewStructuredError("OPAQUE_ERROR", "runtime",
					map[string]string{"msg": fmt.Sprintf("panic: %v", r)}))}
			err = nil
		}
	}()

	result, err := starlark.Call(thread, callable, callArgs, kwargs)
	if err != nil {
		return starlark.Tuple{starlark.Bool(false), attemptErrorValue(err, callable)}, nil
	}
	return starlark.Tuple{starlark.Bool(true), result}, nil
}

// attemptErrorValue 把 attempt 失败的错误转换为结构化 dict {code, kind, params}。
// 结构化错误（*StructuredError）经 errors.As 穿透包装链（EvalError %w）原样透传不降级；
// 裸 Go 错误派生 code（*starlark.Builtin → builtin 名；否则 OPAQUE_ERROR），
// kind="runtime"，Go 错误文本进 params.msg。
func attemptErrorValue(err error, callable starlark.Value) starlark.Value {
	var se *StructuredError
	if errors.As(err, &se) {
		return structuredToDict(se)
	}
	code := "OPAQUE_ERROR"
	if b, ok := callable.(*starlark.Builtin); ok {
		code = b.Name()
	}
	return structuredToDict(NewStructuredError(code, "runtime", map[string]string{"msg": err.Error()}))
}

// ── mkdir_all ────────────────────────────────────────────────────────────────

// starlarkMkdirAll creates a directory and all parents.
func (env *StarlarkEnv) starlarkMkdirAll(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var path starlark.String
	if err := starlark.UnpackArgs("mkdir_all", args, kwargs, "path", &path); err != nil {
		return starlark.None, err
	}
	if err := os.MkdirAll(string(path), 0755); err != nil {
		return starlark.None, fmt.Errorf("mkdir_all: %w", err)
	}
	return starlark.None, nil
}

// ── time_format ──────────────────────────────────────────────────────────────

// starlarkTimeFormat returns the current time formatted per Go layout.
func (env *StarlarkEnv) starlarkTimeFormat(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if len(args) < 1 {
		return starlark.None, fmt.Errorf("time_format: missing layout argument")
	}
	layout, ok := starlark.AsString(args[0])
	if !ok {
		return starlark.None, fmt.Errorf("time_format: layout must be a string, got %s", args[0].Type())
	}
	return starlark.String(time.Now().Format(layout)), nil
}

// ── ticks ────────────────────────────────────────────────────────────────────

// starlarkTicks returns the current Unix time in milliseconds.
// duration 计时基础（报告 duration/total_seconds 由 star 侧两次 ticks 差值算出）。
func (env *StarlarkEnv) starlarkTicks(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	return starlark.MakeInt64(time.Now().UnixMilli()), nil
}

// ── re_match ─────────────────────────────────────────────────────────────────

// starlarkReMatch returns whether the pattern matches the string.
func (env *StarlarkEnv) starlarkReMatch(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if len(args) < 2 {
		return starlark.None, fmt.Errorf("re_match: requires pattern and string")
	}
	pattern, ok := starlark.AsString(args[0])
	if !ok {
		return starlark.None, fmt.Errorf("re_match: pattern must be a string, got %s", args[0].Type())
	}
	s, ok := starlark.AsString(args[1])
	if !ok {
		return starlark.None, fmt.Errorf("re_match: value must be a string, got %s", args[1].Type())
	}
	matched, err := regexp.MatchString(pattern, s)
	if err != nil {
		// 非法正则不是「不匹配」：静默返回 False 会让过滤型剧本静默丢弃全部行。
		return starlark.None, fmt.Errorf("re_match: invalid pattern %q: %w", pattern, err)
	}
	return starlark.Bool(matched), nil
}
