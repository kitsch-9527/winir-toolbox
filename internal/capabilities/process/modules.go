package process

import (
	"fmt"

	ps "github.com/kitsch-9527/wcorefx/process"
	coreps "github.com/kitsch-9527/winir-toolbox/internal/process"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// ProcessModules 是 process_modules builtin：pid 必填，返回
// dict{pid, modules:list, err?}。错误记入 err 字段（旧语义：不硬错误）。
// UnpackArgs 错误自带 process_modules: 前缀。
func ProcessModules(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var pid uint32
	if err := starlark.UnpackArgs("process_modules", args, kwargs, "pid", &pid); err != nil {
		return nil, err
	}
	info := collectModules(coreps.NewProcessCache(), pid)
	return starlarkrt.MarshalValue(info), nil
}

// collectModules 是 process.modules 的 Collect 逻辑体（cache.Get +
// PID 回绕校验 + process.Modules）。
func collectModules(cache *coreps.ProcessCache, pid uint32) coreps.ProcessModulesInfo {
	cp := cache.Get(pid)
	if cp == nil || cp.Basic == nil {
		return coreps.ProcessModulesInfo{Pid: pid, Err: "process not found"}
	}
	if !cache.CheckPidReuse(pid, cp.Basic.CreateTimeRaw) {
		return coreps.ProcessModulesInfo{Pid: pid, Err: "PID reused or process exited"}
	}

	p, err := ps.Open(pid)
	if err != nil {
		return coreps.ProcessModulesInfo{Pid: pid, Err: err.Error()}
	}
	defer p.Close()

	mods, err := p.Modules()
	if err != nil {
		return coreps.ProcessModulesInfo{Pid: pid, Err: err.Error()}
	}

	infos := make([]coreps.ModuleInfo, 0, len(mods))
	for _, m := range mods {
		infos = append(infos, coreps.ModuleInfo{
			Name: m.Name,
			Path: m.Path,
			Base: fmt.Sprintf("0x%x", m.Base),
			Size: fmt.Sprintf("%d", m.Size),
		})
	}
	return coreps.ProcessModulesInfo{Pid: pid, Modules: infos}
}
