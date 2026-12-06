// Package event 提供事件日志能力层的纯 builtin 实现（v3：签名即契约）。
// 由 internal/capabilities 显式注册为 predeclared（event_export/eventlog_read），
// 不再走 Collector/CommandSpec 声明机制。错误统一前缀 event_*:。
// 移植自 legacy collectors/event（丢弃 collector.Context/Extract/OutputSchema）：
// eventlog_read 保留 wevtapi.dll (Vista+) 守卫（read.go），event.export 的
// CommandSpec 缺省 log_type=System 语义由 lib/event.star 包装显式传参保留。
package event

import (
	"fmt"

	coreevent "github.com/kitsch-9527/winir-toolbox/internal/event"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// EventExport 是 event_export builtin：output 必填（导出 .evtx 文件路径）；
// log（数字 1=System 2=Application 3=Security 4=Setup 5=ForwardedEvents）、
// log_type（System/Application/Security 等名）、days（缺省 7，0=全部）——
// 均取旧 CommandSpec 缺省。返回 dict{summary, files}。错误统一前缀 event_export:。
// 缺省语义与旧 CommandSpec 一致：log_type 缺省（未传）→ System；显式 "" 保持空
// （历史接口，BackupEventLogW 空频道回退 Application）。
func EventExport(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var output string
	var log int
	var logTypeV starlark.Value
	var daysV starlark.Value
	if err := starlark.UnpackArgs("event_export", args, kwargs,
		"output", &output,
		"log?", &log,
		"log_type?", &logTypeV,
		"days?", &daysV); err != nil {
		return nil, err
	}
	days := 7
	if daysV != nil {
		if err := starlark.AsInt(daysV, &days); err != nil {
			return nil, fmt.Errorf("event_export: %w", err)
		}
	}

	// log 数字参数映射（EvtTypeMap 1=System..5=ForwardedEvents），优先于 log_type。
	logTypeStr := ""
	if log > 0 {
		if evtType, exists := coreevent.EvtTypeMap[log]; exists {
			logTypeStr = string(evtType)
		}
	}
	// log_type 字符串参数。缺省（未传）→ System（CommandSpec 缺省语义）；
	// 显式传入（含 ""）→ 原样使用——历史接口默认 log_type=""，BackupEventLogW
	// 经典 API 对空频道回退导出 Application（lib/event.star 包装显式传参保留）。
	if logTypeStr == "" {
		if logTypeV == nil {
			logTypeStr = "System"
		} else {
			s, ok := starlark.AsString(logTypeV)
			if !ok {
				return nil, fmt.Errorf("event_export: log_type must be a string")
			}
			logTypeStr = s
		}
	}

	if output == "" {
		output = logTypeStr + ".evtx"
	}

	evType := coreevent.EvtType(logTypeStr)
	filtered, err := coreevent.ExportLogsToEventsFiltered(evType, days, output)
	if err != nil {
		return nil, fmt.Errorf("event_export: %w", err)
	}
	summary := fmt.Sprintf("exported %s (full log)", logTypeStr)
	if filtered {
		summary = fmt.Sprintf("exported %s (%d days)", logTypeStr, days)
	}

	return starlarkrt.MarshalValue(map[string]any{
		"summary": summary,
		"files":   []string{output},
	}), nil
}
