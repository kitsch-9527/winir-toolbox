package process

import (
	coreps "github.com/kitsch-9527/winir-toolbox/internal/process"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// ProcessConnections 是 process_connections builtin：pid 必填，返回
// dict{pid, connections:list}。枚举失败保留已枚举条目（旧语义：不硬错误）。
// UnpackArgs 错误自带 process_connections: 前缀。
func ProcessConnections(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var pid uint32
	if err := starlark.UnpackArgs("process_connections", args, kwargs, "pid", &pid); err != nil {
		return nil, err
	}
	info := collectConnections(coreps.NewProcessCache(), pid)
	return starlarkrt.MarshalValue(info), nil
}

// collectConnections 是 process.connections 的 Collect 逻辑体（cache.Get +
// PID 回绕校验 + GetConnections）。pid 不存在/回绕/枚举失败 → 空连接结果。
func collectConnections(cache *coreps.ProcessCache, pid uint32) coreps.ProcessConnectionsInfo {
	cp := cache.Get(pid)
	if cp == nil || cp.Basic == nil {
		return coreps.ProcessConnectionsInfo{Pid: pid}
	}
	if !cache.CheckPidReuse(pid, cp.Basic.CreateTimeRaw) {
		return coreps.ProcessConnectionsInfo{Pid: pid}
	}

	conns, enumErr := cache.GetConnections(pid)
	if conns == nil {
		conns = []coreps.ConnectionEntry{}
	}
	// 部分枚举失败保留已枚举条目，并把错误写进结果（空列表 ≠ 完整枚举）。
	info := coreps.ProcessConnectionsInfo{Pid: pid, Connections: conns}
	if enumErr != nil {
		info.Err = enumErr.Error()
	}
	return info
}
