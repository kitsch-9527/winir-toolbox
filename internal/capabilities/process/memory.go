package process

import (
	"fmt"
	"unsafe"

	coreps "github.com/kitsch-9527/winir-toolbox/internal/process"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
	"golang.org/x/sys/windows"
)

// VirtualQueryEx 枚举值（winnt.h）：State / Type 全表 + Protect 核心 8 位表
// （修饰位 guard/nocache/writecombine 单独展开后缀；未知值 hex 原样——数据即结论）。
const (
	memStateFree    = 0x10000
	memStateReserve = 0x2000
	memStateCommit  = 0x1000

	memTypePrivate = 0x20000
	memTypeMapped  = 0x40000
	memTypeImage   = 0x100000

	pageGuard        = 0x100
	pageNoCache      = 0x200
	pageWriteCombine = 0x400
)

var memStateNames = map[uint32]string{
	memStateCommit:  "commit",
	memStateReserve: "reserve",
	memStateFree:    "free",
}

var memTypeNames = map[uint32]string{
	memTypePrivate: "private",
	memTypeMapped:  "mapped",
	memTypeImage:   "image",
}

var memProtectCoreNames = map[uint32]string{
	0x01: "noaccess", 0x02: "r", 0x04: "rw", 0x08: "wc",
	0x10: "x", 0x20: "xr", 0x40: "xrw", 0x80: "xwc",
}

// ProcessMemory 是 process_memory builtin：pid 必填，max_regions 缺省 8192
// （防超大进程爆表——截断记 truncated）。返回 dict{pid, regions, truncated?, err?}。
// 用户态只读枚举（VirtualQueryEx，XP 起可用）；OpenProcess 失败（受保护/权限不足）记 err。
func ProcessMemory(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var pid uint32
	var maxRegions int
	if err := starlark.UnpackArgs("process_memory", args, kwargs,
		"pid", &pid,
		"max_regions?", &maxRegions); err != nil {
		return nil, err
	}
	if maxRegions <= 0 {
		maxRegions = 8192
	}
	info := collectMemory(pid, maxRegions)
	return starlarkrt.MarshalValue(info), nil
}

// collectMemory 是 process.memory 的 Collect 逻辑体（OpenProcess QUERY_INFORMATION +
// VirtualQueryEx 步进；free 区域不落表——侦察面是 committed/reserved）。遍历步数
// 防御上限 1e6（地址空间异常时不挂死）。
func collectMemory(pid uint32, maxRegions int) coreps.ProcessMemoryInfo {
	const queryInformation = 0x0400
	h, err := windows.OpenProcess(queryInformation, false, pid)
	if err != nil {
		return coreps.ProcessMemoryInfo{Pid: pid, Err: err.Error()}
	}
	defer windows.CloseHandle(h)

	regions := make([]coreps.MemoryRegionEntry, 0, 256)
	truncated := false
	addr := uintptr(0)
	for i := 0; i < 1000000; i++ {
		var mbi windows.MemoryBasicInformation
		if err := windows.VirtualQueryEx(h, addr, &mbi, unsafe.Sizeof(mbi)); err != nil {
			break // 地址空间尽头（或查询失败——按尽头处理）
		}
		if mbi.RegionSize == 0 {
			break
		}
		if mbi.State != memStateFree && len(regions) < maxRegions {
			regions = append(regions, coreps.MemoryRegionEntry{
				Base:    fmt.Sprintf("0x%X", mbi.BaseAddress),
				Size:    fmt.Sprintf("%d", mbi.RegionSize),
				State:   memName(memStateNames, uint32(mbi.State)),
				Protect: memProtectName(uint32(mbi.Protect)),
				Type:    memName(memTypeNames, uint32(mbi.Type)),
			})
		}
		if len(regions) >= maxRegions {
			truncated = true
			break
		}
		next := mbi.BaseAddress + mbi.RegionSize
		if next <= addr || next < mbi.BaseAddress {
			break // 零步进/回绕 = 尽头（32 位防御）
		}
		addr = next
	}
	return coreps.ProcessMemoryInfo{Pid: pid, Regions: regions, Truncated: truncated}
}

func memName(table map[uint32]string, v uint32) string {
	if n, ok := table[v]; ok {
		return n
	}
	return fmt.Sprintf("0x%X", v)
}

// memProtectName 展开保护属性：核心 8 位查表 + guard/nocache/writecombine 修饰后缀。
func memProtectName(v uint32) string {
	name, ok := memProtectCoreNames[v&0xFF]
	if !ok {
		return fmt.Sprintf("0x%X", v)
	}
	if v&pageGuard != 0 {
		name += "+guard"
	}
	if v&pageNoCache != 0 {
		name += "+nc"
	}
	if v&pageWriteCombine != 0 {
		name += "+wc"
	}
	return name
}
