// Package process 提供进程能力层的纯 builtin 实现（v3：签名即契约）。
// 由 internal/capabilities 显式注册为 predeclared（process_list 等），
// 不再走 Collector/CommandSpec 声明机制。错误统一前缀 process_*:。
// 移植自 legacy collectors/process（丢弃 collector.Context/Extract/DataFieldsFrom）：
// 每个 builtin 独立创建 ProcessCache（与引擎 wrapCollector 每调用新 ctx 的行为一致）。
package process

import (
	"log"
	"math"
	"runtime"
	"sync"
	"time"

	wprocess "github.com/kitsch-9527/wcorefx/process"
	coreps "github.com/kitsch-9527/winir-toolbox/internal/process"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// ProcessList 是 process_list builtin：无参，返回进程列表
// list[dict{pid, ppid, session_id, name, create_time, cpu_percent,
// working_set_kb, private_bytes_kb, path, command_line, user_name}]。
// 减薄：不内建文件哈希（@sha1 已砍）——文件域归 @std:file，消费方按需 file.info 组合。
// 两快照 CPU 测量 + 并行填充。错误统一前缀 process_list:。
func ProcessList(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if err := starlark.UnpackArgs("process_list", args, kwargs); err != nil {
		return nil, err
	}
	procs, err := collectList()
	return starlarkrt.MarshalResult("process_list", procs, err)
}

// ── internal per-PID tracking ───────────────────────────────────────────

type procEntry struct {
	basic      *coreps.ProcessBasicInfo
	userTime   time.Duration // cumulative user time from process.Stat
	kernelTime time.Duration // cumulative kernel time from process.Stat
}

// collectList 是 process.list 的 Collect 逻辑体（保留 kernel 调用，无 ctx 状态依赖）。
func collectList() ([]coreps.ProcessBasicInfo, error) {
	// wcorefx v1.1.0: Stats carries session id, creation time and CPU times,
	// and does not need OpenProcess. It is Vista+; XP falls back to List.
	stats1, err := wprocess.Stats()
	if err != nil {
		return collectListFallback()
	}
	snap1Time := time.Now()

	entries := make(map[uint32]*procEntry, len(stats1))
	for _, si := range stats1 {
		if si.PID == 0 { // idle process
			continue
		}
		entries[si.PID] = &procEntry{
			basic:      basicFromStat(si),
			userTime:   si.User,
			kernelTime: si.Kernel,
		}
	}
	if len(entries) == 0 {
		return []coreps.ProcessBasicInfo{}, nil
	}

	// Sleep 1s for the CPU measurement interval.
	time.Sleep(time.Second)

	stats2, err := wprocess.Stats()
	snap2Time := time.Now()
	elapsedNs := snap2Time.Sub(snap1Time).Nanoseconds()

	if err == nil && elapsedNs > 0 {
		sys2 := make(map[uint32]wprocess.Stat, len(stats2))
		for _, si := range stats2 {
			sys2[si.PID] = si
		}
		cpuCount := runtime.NumCPU()
		if cpuCount <= 0 {
			cpuCount = 1
		}
		for pid, e := range entries {
			si2, ok := sys2[pid]
			if !ok {
				continue // process exited between snapshots
			}
			userDelta := (si2.User - e.userTime).Nanoseconds()
			kernelDelta := (si2.Kernel - e.kernelTime).Nanoseconds()
			totalDelta := userDelta + kernelDelta
			if totalDelta < 0 {
				continue // time counter wraparound (rare)
			}
			cpuPct := float64(totalDelta) / float64(elapsedNs) / float64(cpuCount) * 100
			if maxPct := 100 * float64(cpuCount); cpuPct > maxPct {
				cpuPct = maxPct
			}
			e.basic.CpuPercent = float32(math.Round(cpuPct*100) / 100)
		}
	}

	enrichAll(entries)
	return serializeEntries(entries), nil
}

// collectListFallback enumerates via Toolhelp32 when Stats is unavailable
// (Windows XP). Session id and creation time stay empty; CPU is not measured.
func collectListFallback() ([]coreps.ProcessBasicInfo, error) {
	list, err := wprocess.List()
	if err != nil {
		return nil, err
	}
	entries := make(map[uint32]*procEntry, len(list))
	for _, le := range list {
		if le.PID == 0 {
			continue
		}
		entries[le.PID] = &procEntry{basic: &coreps.ProcessBasicInfo{
			Pid:    le.PID,
			Ppid:   le.ParentPID,
			Name:   le.Name,
			Status: coreps.StatusAlive,
		}}
	}
	enrichAll(entries)
	return serializeEntries(entries), nil
}

func basicFromStat(si wprocess.Stat) *coreps.ProcessBasicInfo {
	rawSec := int64(0)
	createTime := ""
	if !si.CreateTime.IsZero() {
		rawSec = si.CreateTime.Unix()
		createTime = si.CreateTime.Local().Format("2006-01-02 15:04:05")
	}
	return &coreps.ProcessBasicInfo{
		Pid:           si.PID,
		Ppid:          si.ParentPID,
		Name:          si.Name,
		SessionId:     si.SessionID,
		CreateTime:    createTime,
		CreateTimeRaw: rawSec,
		Status:        coreps.StatusAlive,
	}
}

func enrichAll(entries map[uint32]*procEntry) {
	numWorkers := runtime.NumCPU() * 2
	if numWorkers < 2 {
		numWorkers = 2
	}

	pidCh := make(chan uint32, len(entries))
	var wg sync.WaitGroup

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() {
				if r := recover(); r != nil {
					log.Printf("process_list: enrich worker panic: %v", r)
				}
			}()
			for pid := range pidCh {
				enrichProcess(pid, entries[pid].basic)
			}
		}()
	}

	for pid := range entries {
		pidCh <- pid
	}
	close(pidCh)
	wg.Wait()
}

func serializeEntries(entries map[uint32]*procEntry) []coreps.ProcessBasicInfo {
	procs := make([]coreps.ProcessBasicInfo, 0, len(entries))
	for _, e := range entries {
		procs = append(procs, *e.basic)
	}
	return procs
}

// enrichProcess populates Path, CommandLine, UserName, WorkingSetKB,
// PrivateBytesKB, and validates CreateTimeRaw for a single PID.
// One process handle serves every query; methods open a second handle only
// when they need rights beyond query.
func enrichProcess(pid uint32, info *coreps.ProcessBasicInfo) {
	p, err := wprocess.Open(pid)
	if err != nil {
		info.PathErr = err.Error()
		info.CmdLineErr = err.Error()
		info.UserErr = err.Error()
		return
	}
	defer p.Close()

	// ── Path ──
	if path, err := p.Path(); err == nil {
		info.Path = path
	} else {
		info.PathErr = err.Error()
	}

	// ── CommandLine via PEB ──
	if cmdLine, err := p.CommandLine(); err == nil {
		info.CommandLine = cmdLine
	} else {
		info.CmdLineErr = err.Error()
	}

	// ── UserName via token ──
	if acct, err := p.User(); err == nil {
		if acct.Domain != "" {
			info.UserName = acct.Domain + "\\" + acct.Name
		} else {
			info.UserName = acct.Name
		}
	} else {
		info.UserErr = err.Error()
	}

	// ── Memory info ──
	if mem, err := p.MemoryUsage(); err == nil {
		info.WorkingSetKB = mem.WorkingSet / 1024
		info.PrivateBytesKB = mem.Private / 1024
	}

	// ── CreateTime validation ──
	if times, err := p.Times(); err == nil && info.CreateTimeRaw > 0 {
		actualUnixSec := times.Creation.Unix()
		if actualUnixSec <= 0 {
			// System process or protected process — skip reuse check
			return
		}
		if actualUnixSec != info.CreateTimeRaw {
			info.Status = coreps.StatusPidReused
		}
	}
}
