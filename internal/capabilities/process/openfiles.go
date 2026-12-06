package process

import (
	"fmt"

	ps "github.com/kitsch-9527/wcorefx/process"
	coreps "github.com/kitsch-9527/winir-toolbox/internal/process"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// ProcessOpenFiles 是 process_openfiles builtin：pid 必填，返回
// dict{pid, files:list, err?}。打开文件 = 有名字的文件句柄子集
// （句柄表全量走 process_handles）。旧语义：不硬错误。
func ProcessOpenFiles(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var pid uint32
	if err := starlark.UnpackArgs("process_openfiles", args, kwargs, "pid", &pid); err != nil {
		return nil, err
	}
	info := collectOpenFiles(pid)
	return starlarkrt.MarshalValue(info), nil
}

// collectOpenFiles 是 process.openfiles 的 Collect 逻辑体
// （句柄表 + FinalPathName 解析；非提权时可能为空表）。
func collectOpenFiles(pid uint32) coreps.ProcessOpenFilesInfo {
	p, err := ps.Open(pid)
	if err != nil {
		return coreps.ProcessOpenFilesInfo{Pid: pid, Err: err.Error()}
	}
	defer p.Close()

	stats, err := p.OpenFiles()
	if err != nil {
		return coreps.ProcessOpenFilesInfo{Pid: pid, Err: err.Error()}
	}
	infos := make([]coreps.OpenFileEntry, 0, len(stats))
	for _, of := range stats {
		infos = append(infos, coreps.OpenFileEntry{
			Path: of.Path,
			Fd:   fmt.Sprintf("0x%X", of.Handle),
		})
	}
	return coreps.ProcessOpenFilesInfo{Pid: pid, Files: infos}
}
