package process

import (
	"os"

	wcorefxfs "github.com/kitsch-9527/wcorefx/file"
	coreps "github.com/kitsch-9527/winir-toolbox/internal/process"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// ProcessFileInfo 是 process_fileinfo builtin：pid 必填，返回
// dict{pid, path, size?, company?, description?, version?, icon_file?, err?}。
// 错误记入 err 字段（旧语义：不硬错误）。UnpackArgs 错误自带
// process_fileinfo: 前缀。
func ProcessFileInfo(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var pid uint32
	if err := starlark.UnpackArgs("process_fileinfo", args, kwargs, "pid", &pid); err != nil {
		return nil, err
	}
	info := collectFileInfo(coreps.NewProcessCache(), pid)
	return starlarkrt.MarshalValue(info), nil
}

// collectFileInfo 是 process.fileinfo 的 Collect 逻辑体（cache.Get +
// PID 回绕校验 + 可执行文件元信息：大小/版本/公司/描述）。
func collectFileInfo(cache *coreps.ProcessCache, pid uint32) coreps.ProcessFileInfo {
	cp := cache.Get(pid)
	if cp == nil || cp.Basic == nil {
		return coreps.ProcessFileInfo{Pid: pid, Err: "process not found"}
	}
	if !cache.CheckPidReuse(pid, cp.Basic.CreateTimeRaw) {
		return coreps.ProcessFileInfo{Pid: pid, Err: "PID reused or process exited"}
	}

	path := cp.Basic.Path
	if path == "" {
		return coreps.ProcessFileInfo{Pid: pid, Err: "process path not available"}
	}

	info := coreps.ProcessFileInfo{
		Pid:  pid,
		Path: path,
	}

	// File size via os.Stat
	if fi, err := os.Stat(path); err == nil {
		info.Size = fi.Size()
	}

	// Version info (non-critical)
	if fver, err := wcorefxfs.VersionInfo(path); err == nil {
		info.Version = fver.String()
	}

	// Company name (non-critical)
	if company, err := wcorefxfs.Info(path, wcorefxfs.CompanyName, nil); err == nil {
		info.Company = company
	}

	// File description (non-critical)
	if desc, err := wcorefxfs.Info(path, wcorefxfs.FileDescription, nil); err == nil {
		info.Description = desc
	}
	return info
}
