package process

import (
	"fmt"

	ps "github.com/kitsch-9527/wcorefx/process"
	coreps "github.com/kitsch-9527/winir-toolbox/internal/process"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// ProcessHandles 是 process_handles builtin：pid 必填，返回
// dict{pid, handles:list, err?}。枚举失败记入 err 字段（旧语义：不硬错误）。
// v1 边界：只有句柄值/类型/授予访问，无对象名（NtQueryObject 名字解析不在
// wcorefx；有名字的文件句柄走 process_openfiles）。
func ProcessHandles(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var pid uint32
	if err := starlark.UnpackArgs("process_handles", args, kwargs, "pid", &pid); err != nil {
		return nil, err
	}
	info := collectHandles(pid)
	return starlarkrt.MarshalValue(info), nil
}

// collectHandles 是 process.handles 的 Collect 逻辑体（SystemExtendedHandleInformation
// 全量句柄表按 PID 过滤 + NtQueryObject 类型名；非提权时 TypeName 可能为空）。
func collectHandles(pid uint32) coreps.ProcessHandlesInfo {
	p, err := ps.Open(pid)
	if err != nil {
		return coreps.ProcessHandlesInfo{Pid: pid, Err: err.Error()}
	}
	defer p.Close()

	entries, err := p.Handles()
	if err != nil {
		return coreps.ProcessHandlesInfo{Pid: pid, Err: err.Error()}
	}
	infos := make([]coreps.HandleEntry, 0, len(entries))
	for _, h := range entries {
		infos = append(infos, coreps.HandleEntry{
			HandleId:      h.Value,
			Type:          h.Type,
			GrantedAccess: fmt.Sprintf("0x%08X", h.Access),
		})
	}
	return coreps.ProcessHandlesInfo{Pid: pid, Handles: infos}
}
