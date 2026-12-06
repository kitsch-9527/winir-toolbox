package engine

import (
	"fmt"
	"strings"

	"github.com/kitsch-9527/winir-toolbox/internal/common"
	"github.com/kitsch-9527/winir-toolbox/internal/stdio"
	"go.starlark.net/starlark"
)

// ── fail ─────────────────────────────────────────────────────────────────────

// starlarkFail 是语言级诊断输出（编译器式）：fail(code, kind, **params) →
// *StructuredError，冒泡为 EvalError，顶层 RenderError 恢复 Code/Kind/Params。
// 单契约（完全破坏性）：fail("msg") 单字符串不合法——arity 错误即报 code+kind
// 缺失（星层 errors.star _raise 已保证全部调用带 code/kind）。
func (env *StarlarkEnv) starlarkFail(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if len(args) < 2 {
		return nil, fmt.Errorf("fail: requires code and kind")
	}
	code, codeOK := starlark.AsString(args[0])
	kind, kindOK := starlark.AsString(args[1])
	if !codeOK || !kindOK {
		return nil, fmt.Errorf("fail: code and kind must be strings")
	}
	params := make(map[string]string, len(kwargs))
	for _, kw := range kwargs {
		name, nameOK := starlark.AsString(kw[0])
		if !nameOK {
			continue
		}
		val, valOK := starlark.AsString(kw[1])
		if !valOK {
			val = kw[1].String()
		}
		params[name] = val
	}
	return nil, NewStructuredError(code, kind, params)
}

// ── print ────────────────────────────────────────────────────────────────────

// starlarkPrint prints the arguments using the thread's Print function.
func (env *StarlarkEnv) starlarkPrint(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	parts := make([]string, len(args))
	for i, arg := range args {
		parts[i] = arg.String()
	}
	msg := strings.Join(parts, " ")
	if thread.Print != nil {
		thread.Print(thread, msg)
	}
	return starlark.None, nil
}

// ── log ──────────────────────────────────────────────────────────────────────

// starlarkLog logs a message to stderr with a level prefix.
// msg can be a string or a dict with language keys.
func (env *StarlarkEnv) starlarkLog(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if len(args) < 2 {
		return starlark.None, fmt.Errorf("log: requires level and message")
	}
	level, ok := starlark.AsString(args[0])
	if !ok {
		return starlark.None, fmt.Errorf("log: level must be a string, got %s", args[0].Type())
	}
	msg := env.resolveLangString(args[1])
	_ = stdio.ErrFln(stdio.Enc(stdio.Encoding), "[%s] %s", level, msg)
	return starlark.None, nil
}

// ── assert ───────────────────────────────────────────────────────────────────

// starlarkAssert asserts that a condition is truthy.
func (env *StarlarkEnv) starlarkAssert(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if len(args) == 0 {
		return starlark.None, fmt.Errorf("assert: missing condition")
	}
	cond := args[0].Truth()
	if !cond {
		msg := "assertion failed"
		if len(args) > 1 {
			msg = env.resolveLangString(args[1])
		}
		return nil, fmt.Errorf("%s", msg)
	}
	return starlark.None, nil
}

// ── resolveLangString ────────────────────────────────────────────────────────

// resolveLangString returns the string representation of v.
// If v is a dict, it builds a LocalizedText and picks via env.lang with a
// deterministic fallback (exact → "en" → "zh" → any). Centralizes selection
// in internal/common.LocalizedText.PickLang — previously the fallback hit an
// arbitrary first dict item (random map iteration order).
func (env *StarlarkEnv) resolveLangString(v starlark.Value) string {
	if dict, ok := v.(*starlark.Dict); ok {
		lt := common.LocalizedText{}
		for _, item := range dict.Items() {
			if k, ok := item[0].(starlark.String); ok {
				if s, ok := item[1].(starlark.String); ok {
					lt[string(k)] = string(s)
				}
			}
		}
		return lt.PickLang(env.lang)
	}
	if s, ok := v.(starlark.String); ok {
		return string(s)
	}
	return v.String()
}
