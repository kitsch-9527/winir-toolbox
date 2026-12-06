package windows

import (
	"fmt"
	"strings"

	"go.starlark.net/starlark"
	"golang.org/x/sys/windows"
)

// EnvExpand 是 env_expand builtin：str 必填，展开其中 %VAR% 环境变量引用
// （kernel32 ExpandEnvironmentStringsW），未定义变量原样保留。返回展开后字符串。
// 错误统一前缀 env_expand:。纯原语：无缓存、无逻辑（XP nt51 386 原生可用）。
//
// 用法（star 侧经 @std:windows 包装为 Result）：
//
//	windows.expand("%APPDATA%\\Microsoft\\Windows") → %USERPROFILE%\AppData\Roaming\...
func EnvExpand(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var s string
	if err := starlark.UnpackArgs("env_expand", args, kwargs, "str", &s); err != nil {
		return nil, err
	}
	expanded, err := expandEnv(s)
	if err != nil {
		return nil, fmt.Errorf("env_expand: %w", err)
	}
	return starlark.String(expanded), nil
}

// expandEnv 调 ExpandEnvironmentStringsW，带缓冲增长循环。
// 返回字符数 n 的语义：缓冲足够 → 拷贝字符数（含结尾 NUL）；缓冲不足 →
// 所需字符数（含 NUL，此时 err 可能为 ERROR_SUCCESS 或 ERROR_MORE_DATA）。
// 以 n > len(buf) 判增长，err 仅缓冲足够时才算失败。
// 展开前先做 WoW64 修正（rewriteProgramFiles64）。
func expandEnv(s string) (string, error) {
	s = rewriteProgramFiles64(s)
	src, err := windows.UTF16PtrFromString(s)
	if err != nil {
		return "", err
	}
	buf := make([]uint16, len(s)+1)
	for {
		n, err := windows.ExpandEnvironmentStrings(src, &buf[0], uint32(len(buf)))
		if int(n) > len(buf) {
			buf = make([]uint16, int(n))
			continue
		}
		if err != nil {
			return "", err
		}
		if n > 0 {
			return windows.UTF16ToString(buf[:n-1]), nil
		}
		return "", nil
	}
}

// rewriteProgramFiles64 大小写不敏感地把 %PROGRAMFILES%/%COMMONPROGRAMFILES% 替换为
// 64 位路径（%ProgramW6432%/%CommonProgramW6432%，仅 x64 系统定义）——32 位进程
// 里 ExpandEnvironmentStrings 会把它们重定向到 `(x86)`，但服务/启动项路径多指 64 位
// Program Files；32 位系统（XP，无 WoW64）无 ProgramW6432 → 原样保留走原展开。
func rewriteProgramFiles64(s string) string {
	prog64, _ := windows.Getenv("ProgramW6432")
	common64, _ := windows.Getenv("CommonProgramW6432")
	if prog64 == "" && common64 == "" {
		return s
	}
	var sb strings.Builder
	rest := s
	for {
		i := strings.IndexByte(rest, '%')
		if i < 0 {
			sb.WriteString(rest)
			break
		}
		sb.WriteString(rest[:i])
		after := rest[i+1:]
		j := strings.IndexByte(after, '%')
		if j < 0 {
			sb.WriteString("%")
			sb.WriteString(after)
			break
		}
		name := after[:j]
		val := ""
		switch strings.ToUpper(name) {
		case "PROGRAMFILES":
			val = prog64
		case "COMMONPROGRAMFILES":
			val = common64
		}
		if val != "" {
			sb.WriteString(val)
		} else {
			sb.WriteString("%")
			sb.WriteString(name)
			sb.WriteString("%")
		}
		rest = after[j+1:]
	}
	return sb.String()
}
