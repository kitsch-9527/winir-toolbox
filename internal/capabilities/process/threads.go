package process

import (
	ps "github.com/kitsch-9527/wcorefx/process"
	coreps "github.com/kitsch-9527/winir-toolbox/internal/process"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// ProcessThreads 是 process_threads builtin：pid 必填，返回
// dict{pid, threads:list, err?}。枚举失败记入 err 字段（旧语义：不硬错误）。
// UnpackArgs 错误自带 process_threads: 前缀。
func ProcessThreads(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var pid uint32
	if err := starlark.UnpackArgs("process_threads", args, kwargs, "pid", &pid); err != nil {
		return nil, err
	}
	info := collectThreads(pid)
	return starlarkrt.MarshalValue(info), nil
}

// collectThreads 是 process.threads 的 Collect 逻辑体（Toolhelp 线程快照按 PID 过滤）。
func collectThreads(pid uint32) coreps.ProcessThreadsInfo {
	p, err := ps.Open(pid)
	if err != nil {
		return coreps.ProcessThreadsInfo{Pid: pid, Err: err.Error()}
	}
	defer p.Close()

	threads, err := p.Threads()
	if err != nil {
		return coreps.ProcessThreadsInfo{Pid: pid, Err: err.Error()}
	}
	infos := make([]coreps.ThreadEntry, 0, len(threads))
	for _, th := range threads {
		infos = append(infos, coreps.ThreadEntry{
			ThreadId:     th.ID,
			OwnerPid:     pid,
			BasePriority: th.BasePriority,
		})
	}
	return coreps.ProcessThreadsInfo{Pid: pid, Threads: infos}
}
