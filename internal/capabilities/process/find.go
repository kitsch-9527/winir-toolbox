package process

import (
	"strings"

	wprocess "github.com/kitsch-9527/wcorefx/process"
	coreps "github.com/kitsch-9527/winir-toolbox/internal/process"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// ProcessFind 是 process_find builtin：name 必填，返回匹配进程
// list[dict]（结构同 process_list，无 @sha1——减薄后不内建文件哈希）。
// 旧 detail 参数无实际分支（两条路径都 append info），不暴露。错误统一前缀 process_find:。
func ProcessFind(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var name string
	if err := starlark.UnpackArgs("process_find", args, kwargs, "name", &name); err != nil {
		return nil, err
	}
	results, err := collectFind(name)
	return starlarkrt.MarshalResult("process_find", results, err)
}

// collectFind 是 process.find 的 Collect 逻辑体（按名称匹配 + 逐 PID 填充）。
func collectFind(procName string) ([]coreps.ProcessBasicInfo, error) {
	// Keep the old exact, case-insensitive match. process.Find matches a
	// substring, so "cmd" would also return "cmd.exe".
	entries, err := wprocess.List()
	if err != nil {
		return nil, err
	}

	results := make([]coreps.ProcessBasicInfo, 0, len(entries))
	for _, e := range entries {
		if e.PID == 0 || !strings.EqualFold(e.Name, procName) {
			continue
		}
		info := coreps.ProcessBasicInfo{
			Pid:    e.PID,
			Ppid:   e.ParentPID,
			Name:   e.Name,
			Status: coreps.StatusAlive,
		}
		enrichProcess(e.PID, &info)
		results = append(results, info)
	}
	return results, nil
}
