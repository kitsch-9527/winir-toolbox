package process

import (
	"strings"

	ps "github.com/kitsch-9527/wcorefx/process"
	coreps "github.com/kitsch-9527/winir-toolbox/internal/process"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// ProcessEnv 是 process_env builtin：pid 必填，返回
// dict{pid, vars:list, err?}。PEB 环境块读取（XP~Win11，跨位宽）。
// 旧语义：不硬错误。
func ProcessEnv(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var pid uint32
	if err := starlark.UnpackArgs("process_env", args, kwargs, "pid", &pid); err != nil {
		return nil, err
	}
	info := collectEnv(pid)
	return starlarkrt.MarshalValue(info), nil
}

// collectEnv 是 process.env 的 Collect 逻辑体（PEB → RTL_USER_PROCESS_PARAMETERS
// → Environment 块；"NAME=value" 逐条拆分）。
func collectEnv(pid uint32) coreps.ProcessEnvInfo {
	p, err := ps.Open(pid)
	if err != nil {
		return coreps.ProcessEnvInfo{Pid: pid, Err: err.Error()}
	}
	defer p.Close()

	vars, err := p.Environment()
	if err != nil {
		return coreps.ProcessEnvInfo{Pid: pid, Err: err.Error()}
	}
	infos := make([]coreps.EnvVarEntry, 0, len(vars))
	for _, v := range vars {
		name, value := v, ""
		if i := strings.Index(v, "="); i >= 0 {
			name, value = v[:i], v[i+1:]
		}
		infos = append(infos, coreps.EnvVarEntry{Name: name, Value: value})
	}
	return coreps.ProcessEnvInfo{Pid: pid, Vars: infos}
}
