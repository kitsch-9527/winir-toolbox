// Package capabilities 承载 Go 能力层（v3：纯 builtin，签名即契约）。
// 显式注册表 + 名字集；predeclared 从表生成（不再遍历 CommandSpecProvider）。
package capabilities

import (
	capcommand "github.com/kitsch-9527/winir-toolbox/internal/capabilities/command"
	"github.com/kitsch-9527/winir-toolbox/internal/capabilities/dns"
	capdriver "github.com/kitsch-9527/winir-toolbox/internal/capabilities/driver"
	"github.com/kitsch-9527/winir-toolbox/internal/capabilities/event"
	capfile "github.com/kitsch-9527/winir-toolbox/internal/capabilities/file"
	"github.com/kitsch-9527/winir-toolbox/internal/capabilities/filesystem"
	capjson "github.com/kitsch-9527/winir-toolbox/internal/capabilities/json"
	capnet "github.com/kitsch-9527/winir-toolbox/internal/capabilities/network"
	capos "github.com/kitsch-9527/winir-toolbox/internal/capabilities/os"
	"github.com/kitsch-9527/winir-toolbox/internal/capabilities/process"
	"github.com/kitsch-9527/winir-toolbox/internal/capabilities/registry"
	capsec "github.com/kitsch-9527/winir-toolbox/internal/capabilities/sec"
	capsvc "github.com/kitsch-9527/winir-toolbox/internal/capabilities/svc"
	capsystem "github.com/kitsch-9527/winir-toolbox/internal/capabilities/system"
	captask "github.com/kitsch-9527/winir-toolbox/internal/capabilities/task"
	capwindows "github.com/kitsch-9527/winir-toolbox/internal/capabilities/windows"
	capwmi "github.com/kitsch-9527/winir-toolbox/internal/capabilities/wmi"
	capzip "github.com/kitsch-9527/winir-toolbox/internal/capabilities/zip"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// BuiltinFunc 是 starlark-go builtin 签名。
type BuiltinFunc func(*starlark.Thread, *starlark.Builtin, starlark.Tuple, []starlark.Tuple) (starlark.Value, error)

// BuiltinDef 描述一个能力 builtin 的注册项。
type BuiltinDef struct {
	Name string
	Fn   BuiltinFunc
}

// allBuiltinDefs 是 capabilities 全表的单一声明切片（18 域：registry + dns + os +
// filesystem + process + network + event + system + sec + svc + driver + wmi +
// command + file + json + windows + zip + task）。域顺序固定（registry 起），
// 每域内条目即该域的实现（名字 + Fn）。这是能力 builtin 名与实现的单一事实来源——
// 18 个同构 XxxBuiltins() + append 连表已折叠于此，零行为变化。
// 消费端：AllBuiltinDefs()/CapabilityBuiltinNames() 是它的投影。
// SystemScan 批（2026-10）：process 域 +5（threads/handles/openfiles/env/protection/windows
// 净增 6——模块视图/网络连接等既有），file 域 +1（pe）。
//
// 退役注记（io+copy 重设计与文件语义并入）：
// - filesystem_copy 已退役（fs.copy → @lib:copy，表移除）
// - file_read 已退役（语义并入 @std:file.read_text，孤儿补注册移除）
var allBuiltinDefs = []BuiltinDef{
	// registry 域
	{"registry_query", registry.RegistryQuery},
	{"registry_list_keys", registry.RegistryListKeys},
	{"registry_export", registry.RegistryExport},
	// dns 域
	{"dns_cache", dns.DnsCache},
	// os 域
	{"os_info", capos.OsInfo},
	{"os_memory", capos.OsMemory},
	// filesystem 域
	{"filesystem_list", filesystem.FilesystemList},
	{"filesystem_tree", filesystem.FilesystemTree},
	{"filesystem_find", filesystem.FilesystemFind},
	// process 域
	{"process_list", process.ProcessList},
	{"process_find", process.ProcessFind},
	{"process_connections", process.ProcessConnections},
	{"process_modules", process.ProcessModules},
	{"process_threads", process.ProcessThreads},
	{"process_handles", process.ProcessHandles},
	{"process_openfiles", process.ProcessOpenFiles},
	{"process_env", process.ProcessEnv},
	{"process_protection", process.ProcessProtection},
	{"process_windows", process.ProcessWindows},
	{"process_memory", process.ProcessMemory},
	{"process_fileinfo", process.ProcessFileInfo},
	{"process_signature", process.ProcessSignature},
	{"process_token", process.ProcessToken},
	// network 域（wfp/route 的 Vista 守卫已内联进 builtin，XP 友好错误见 network/vista.go）
	{"network_ports", capnet.NetworkPorts},
	{"network_wfp", capnet.NetworkWfp},
	{"network_if", capnet.NetworkIf},
	{"network_route", capnet.NetworkRoute},
	{"network_adapter_detail", capnet.NetworkAdapterDetail},
	// event 域（eventlog_read 保留 wevtapi.dll (Vista+) 守卫，见 event/read.go）
	{"event_export", event.EventExport},
	{"eventlog_read", event.EventLogRead},
	// system 域
	{"system_info", capsystem.SystemInfo},
	{"system_hardware", capsystem.SystemHardware},
	// sec 域（纯计算模块，lib/sec.star 直接暴露，不包 Result）
	{"sec_elevation", capsec.SecElevation},
	// svc 域
	{"svc_list", capsvc.SvcList},
	// driver 域
	{"driver_list", capdriver.DriverList},
	// wmi 域
	{"wmi_query", capwmi.WmiQuery},
	// command 域
	{"command_run", capcommand.CommandRun},
	// file 域
	{"file_info", capfile.FileInfo},
	{"file_hash", capfile.FileHash},
	{"file_signature", capfile.FileSignature},
	{"file_icon", capfile.FileIcon},
	{"file_link_target", capfile.FileLinkTarget},
	{"file_pe", capfile.FilePe},
	// json 域
	{"json_read", capjson.JsonRead},
	{"json_query", capjson.JsonQuery},
	{"json_has", capjson.JsonHas},
	// windows 域
	{"windows_path", capwindows.WindowsPath},
	{"env_expand", capwindows.EnvExpand},
	{"windows_indirect_string", capwindows.IndirectString},
	// zip 域
	{"zip_pack", capzip.ZipPack},
	// task 域
	{"task_list", captask.TaskList},
}

// AllBuiltinDefs 返回 capabilities 全表（18 域）的单连表。单一声明切片 allBuiltinDefs
// 的投影（保序、共享底层数组——调用方只读）。internal/engine RegisterPredeclared 运行时
// 注册消费；CapabilityBuiltinNames 是它的名字投影。
func AllBuiltinDefs() []BuiltinDef {
	return allBuiltinDefs
}

// CapabilityBuiltinNames 返回全部能力 builtin 名（allBuiltinDefs 的 Name 投影，保序）。
// compile-star 编译标准库（全量谓词）与 internal/engine 注册运行时实现共用。
func CapabilityBuiltinNames() []string {
	defs := AllBuiltinDefs()
	names := make([]string, len(defs))
	for i, d := range defs {
		names[i] = d.Name
	}
	return names
}

// CapabilitiesPredeclaredNameSet 返回 predeclared 全名集的单一并集函数：
// internal/starlark 提供的名（语言原语 + 动作 builtin + __test_file__）∪ 本包能力 builtin 名。
// 这是「并集三处拼装」收敛后的唯一并集点——三个消费端（internal/engine RegisterPredeclared
// 的名字投影、cmd/compile-star 全量谓词、internal/engine 测试期望键集）都从它派生，不再
// 各自手拼。放本包而非 internal/starlark 的原因：internal/capabilities/* 已 import internal/starlark，
// 反向并集会成环（registry builtin 用 internal/starlark.MarshalValue）。
func CapabilitiesPredeclaredNameSet() map[string]bool {
	names := starlarkrt.FullPredeclaredNameSet()
	for _, n := range CapabilityBuiltinNames() {
		names[n] = true
	}
	return names
}
