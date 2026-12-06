// Package task 提供计划任务能力层的纯 builtin 实现（v3：签名即契约）。
// 由 internal/capabilities 显式注册为 predeclared（task_list），
// 不再走 Collector/CommandSpec 声明机制。错误统一前缀 task_list:。
// 移植自 legacy collectors/task（丢弃 collector.Context/OutputSchema）；
// 保留可用 wcorefx/task 的 XML 文件解析实现（持久化场景预留，lib/task.star
// wrapper 暴露为 Result）。
package task

import (
	wctask "github.com/kitsch-9527/wcorefx/task"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// TaskList 是 task_list builtin：无参，返回计划任务列表 list[dict]
// （TaskInfo 字段：Name/Path/Enabled/Command/Arguments/...）。
// 错误统一前缀 task_list:。
func TaskList(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if err := starlark.UnpackArgs("task_list", args, kwargs); err != nil {
		return nil, err
	}
	tasks, err := wctask.ListWithTimes()
	return starlarkrt.MarshalResult("task_list", tasks, err)
}
