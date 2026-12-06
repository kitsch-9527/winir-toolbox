package process

import (
	"fmt"
	"log"
	"net"
	"strconv"
	"sync"
	"time"
	"unsafe"

	wprocess "github.com/kitsch-9527/wcorefx/process"
	kernnet "github.com/kitsch-9527/winir-toolbox/internal/kernel/net"
	"golang.org/x/sys/windows"
)

// ProcessCache 是引擎级缓存，在 RunContext 中初始化，collect 周期结束时释放。
// 对剧本作者完全透明，不暴露任何接口。
type ProcessCache struct {
	entries map[uint32]*CachedProcess
	mu      sync.RWMutex

	// ── 隐式系统级缓存（handles + connections）──
	rawHandles        []systemHandleTableEntryEx
	handlesCached     bool
	rawConnections    []ConnectionEntry // 全局连接表（GetExtendedTcpTable + GetExtendedUdpTable）
	connectionsCached bool
	connectionsErr    error // 首次枚举的部分失败（缓存后每次返回，避免误报空=完整）

	// ── 全量快照标记 ──
	snapshotDone bool
}

// CachedProcess 表示缓存的进程信息。
type CachedProcess struct {
	Pid uint32 // 不可变

	Basic       *ProcessBasicInfo       // process.list 预填，或首次 Get() 触发
	Modules     *ProcessModulesInfo     // process.modules 枚举时填充
	Connections *ProcessConnectionsInfo // process.connections 枚举时填充
	FileInfo    *ProcessFileInfo        // process.fileinfo 枚举时填充
	Signature   *ProcessSignatureInfo   // process.signature 枚举时填充
	Token       *ProcessTokenInfo       // process.token 枚举时填充
	// (预留：Threads, Environment, Handles)
}

// NewProcessCache 创建新的 ProcessCache。
func NewProcessCache() *ProcessCache {
	return &ProcessCache{
		entries: make(map[uint32]*CachedProcess),
	}
}

// ── Get / 隐式全量快照 ────────────────────────────────────────────────

// Get 返回指定 PID 的 CachedProcess。
// 如果 entries[pid] 不存在，触发一次全量 NtQuerySystemInformation 快照填充所有当前活跃 PID。
// 快照只做一次（snapshotDone flag），后续 Get 不存在 PID 时返回 nil。
// 不阻塞 CPU 两快照和 Path 并行填充（由 process.list 的 Prefetch 负责）。
func (c *ProcessCache) Get(pid uint32) *CachedProcess {
	c.mu.RLock()
	if e, ok := c.entries[pid]; ok {
		c.mu.RUnlock()
		return e
	}
	c.mu.RUnlock()

	c.mu.Lock()
	defer c.mu.Unlock()

	if e, ok := c.entries[pid]; ok { // double-check
		return e
	}
	if c.snapshotDone {
		return nil // PID 在 OS 中不存在
	}

	// 全量快照：填充所有当前进程的身份信息
	c.takeSnapshot()
	return c.entries[pid]
}

// snapshotEntry 是惰性快照所需的最小进程字段集。
// wcorefx v1.1.0 把旧的 ps.SystemProcessInfo 拆成 Stats（Vista+ 内核统计）与
// List（Toolhelp32，XP+）两条路径；两者字段不同，这里先归一化再入缓存。
type snapshotEntry struct {
	PID        uint32
	ParentPID  uint32
	Name       string
	SessionID  uint32
	CreateTime time.Time // XP 的 List 回退不提供，为零值
}

// snapshotProcesses 读取系统进程表。
// 优先 Stats：它带 SessionID 与创建时间，且不依赖 OpenProcess；XP 上 Stats
// 返回 ErrUnsupported，回退 List 保留 PID/PPID/Name（会话与创建时间留空）。
func snapshotProcesses() ([]snapshotEntry, error) {
	stats, err := wprocess.Stats()
	if err == nil {
		entries := make([]snapshotEntry, 0, len(stats))
		for _, stat := range stats {
			entries = append(entries, snapshotEntry{
				PID:        stat.PID,
				ParentPID:  stat.ParentPID,
				Name:       stat.Name,
				SessionID:  stat.SessionID,
				CreateTime: stat.CreateTime,
			})
		}
		return entries, nil
	}

	list, listErr := wprocess.List()
	if listErr != nil {
		return nil, fmt.Errorf("process snapshot: Stats: %v; List: %w", err, listErr)
	}
	entries := make([]snapshotEntry, 0, len(list))
	for _, entry := range list {
		entries = append(entries, snapshotEntry{
			PID:       entry.PID,
			ParentPID: entry.ParentPID,
			Name:      entry.Name,
		})
	}
	return entries, nil
}

// takeSnapshot 执行全量快照，填充 entries。
// 调用方必须持有 c.mu 写锁。
func (c *ProcessCache) takeSnapshot() {
	if c.snapshotDone {
		return
	}

	entries, err := snapshotProcesses()
	if err != nil {
		log.Printf("process snapshot: %v", err)
		return
	}

	for _, se := range entries {
		if se.PID == 0 { // PID 0 = Idle process
			continue
		}
		if _, exists := c.entries[se.PID]; exists {
			continue
		}
		createTime := ""
		var rawSec int64
		if !se.CreateTime.IsZero() {
			rawSec = se.CreateTime.Unix()
			createTime = se.CreateTime.Local().Format("2006-01-02 15:04:05")
		}
		c.entries[se.PID] = &CachedProcess{
			Pid: se.PID,
			Basic: &ProcessBasicInfo{
				Pid:           se.PID,
				Ppid:          se.ParentPID,
				Name:          se.Name,
				SessionId:     se.SessionID,
				CreateTime:    createTime,
				CreateTimeRaw: rawSec,
				Status:        StatusAlive,
			},
		}
	}
	c.snapshotDone = true
}

// StoreBasic inserts a ProcessBasicInfo entry into the cache.
// Used by process.list to pre-populate after its own two-snapshot CPU computation.
// Does not trigger the lazy snapshot.
func (c *ProcessCache) StoreBasic(basic *ProcessBasicInfo) {
	c.mu.Lock()
	defer c.mu.Unlock()

	pid := basic.Pid
	if existing, ok := c.entries[pid]; ok {
		existing.Basic = basic
		return
	}
	c.entries[pid] = &CachedProcess{
		Pid:   pid,
		Basic: basic,
	}
}

// ── CheckPidReuse ──────────────────────────────────────────────────────

// CheckPidReuse 检查指定 PID 的 CreateTime 是否与预期匹配。
// 用于 PID 回绕防护。
//
// 校验步骤：
// 1. 从 cache 获取 CachedProcess（Get 触发快照）
// 2. 已标记 StatusExited → 直接拒绝
// 3. OpenProcess + GetProcessTimes 获取当前 CreateTime
// 4. 比对 actual（GetProcessTimes 返回）与 expected（快照时记录）
//
// 匹配 → true；不匹配（或任何错误）→ false。
func (c *ProcessCache) CheckPidReuse(pid uint32, expectedCreateTime int64) bool {
	ep := c.Get(pid)
	if ep == nil || ep.Basic == nil {
		return false
	}

	// 如果进程已标记为退出，直接拒绝
	if ep.Basic.Status == StatusExited {
		return false
	}

	// 快照未提供创建时间（Windows XP 无 Stats，List 回退的 CreateTime 为零值）：
	// 「未知」不等于「不匹配」——保守接受。否则 XP 上 token/modules/signature/
	// fileinfo/connections 会把每个 PID 都判成已复用，深查全部失败。
	if expectedCreateTime == 0 {
		return true
	}

	// OpenProcess + GetProcessTimes 轻量校验。
	// Windows XP 没有 PROCESS_QUERY_LIMITED_INFORMATION；失败时回退到
	// PROCESS_QUERY_INFORMATION（与 wcorefx process.queryAccess 同策略）。
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		h, err = windows.OpenProcess(windows.PROCESS_QUERY_INFORMATION, false, pid)
	}
	if err != nil {
		ep.Basic.Status = StatusExited
		return false
	}
	defer windows.CloseHandle(h)

	var createTime, exitTime, kernelTime, userTime windows.Filetime
	err = windows.GetProcessTimes(h, &createTime, &exitTime, &kernelTime, &userTime)
	if err != nil {
		return false // 保守：校验失败时跳过
	}

	// SystemProcessInfo only gives second-granularity, so compare at second level.
	// Filetime.Nanoseconds() in golang.org/x/sys v0.28+ already returns
	// nanoseconds since Unix epoch (1970-01-01), matching the epoch of
	// CreateTimeRaw from takeSnapshot().
	actualUnixNs := createTime.Nanoseconds()
	if actualUnixNs <= 0 {
		// System process (PID 4) and some protected processes may return
		// zeroed or invalid Filetime. Accept as "matched" to avoid false
		// PID-reuse rejection.
		return true
	}
	actualUnixSec := actualUnixNs / 1_000_000_000
	if actualUnixSec != expectedCreateTime {
		ep.Basic.Status = StatusPidReused
		log.Printf("PID %d reused: expected createTime %d (Unix epoch), got %d (Unix epoch)",
			pid, expectedCreateTime, actualUnixSec)
		return false
	}
	return true
}

// ── GetHandles 隐式缓存 ───────────────────────────────────────────────

// GetHandles 返回指定 PID 的句柄列表。
// 首次调用触发生成：NtQuerySystemInformation(ExtendedHandleInfo) → 全量句柄表 → 缓存
// 后续调用直接按 PID 过滤缓存表。
func (c *ProcessCache) GetHandles(pid uint32) ([]HandleEntry, error) {
	c.mu.Lock()
	if !c.handlesCached {
		entries, err := querySystemHandleEntries()
		if err != nil {
			c.mu.Unlock()
			return nil, err
		}
		c.rawHandles = entries
		c.handlesCached = true
	}
	handles := c.rawHandles
	c.mu.Unlock()

	// 按 PID 过滤（不在锁内执行，减少锁持有时间）
	return filterHandlesByPID(handles, pid), nil
}

// ── GetConnections 隐式缓存 ───────────────────────────────────────────

// GetConnections 返回指定 PID 的网络连接列表。
// 首次调用触发生成：GetExtendedTcpTable + GetExtendedUdpTable 全量枚举 → 缓存
// 后续调用直接按 PID 过滤缓存表。
func (c *ProcessCache) GetConnections(pid uint32) ([]ConnectionEntry, error) {
	c.mu.Lock()
	if !c.connectionsCached {
		// 连接枚举的唯一所有者是 kernel/net（ProcInfo 一次枚举 TCP4/6 + UDP4/6）；
		// 这里只做字段映射（NetWorkEndpointItem → ConnectionEntry），不再包 4 个薄枚举。
		// 部分枚举失败时保留已枚举到的条目（结果契约：不硬错误），仅记日志。
		items, enumErr := kernnet.ProcInfo(-1)
		if enumErr != nil {
			log.Printf("process connections: partial endpoint enumeration: %v", enumErr)
			c.connectionsErr = enumErr
		}
		all := make([]ConnectionEntry, 0, len(items))
		for _, item := range items {
			all = append(all, netEndpointToConnEntry(item))
		}
		c.rawConnections = all
		c.connectionsCached = true
	}
	conns := c.rawConnections
	enumErr := c.connectionsErr
	c.mu.Unlock()

	// 按 PID 过滤；部分枚举失败随结果返回，避免把“枚举失败”误报成“没有连接”。
	return filterConnectionsByPID(conns, pid), enumErr
}

// ── filterHandlesByPID ─────────────────────────────────────────────────

// filterHandlesByPID 从系统句柄表中过滤出指定 PID 的句柄。
func filterHandlesByPID(entries []systemHandleTableEntryEx, pid uint32) []HandleEntry {
	var result []HandleEntry
	for _, entry := range entries {
		if uintptr(entry.UniqueProcessId) != uintptr(pid) {
			continue
		}
		result = append(result, HandleEntry{
			HandleId:      uint64(entry.HandleValue),
			GrantedAccess: fmt.Sprintf("0x%08X", entry.GrantedAccess),
		})
	}
	return result
}

// ── filterConnectionsByPID ─────────────────────────────────────────────

// filterConnectionsByPID 从全局连接表中过滤出指定 PID 的连接。
func filterConnectionsByPID(entries []ConnectionEntry, pid uint32) []ConnectionEntry {
	var result []ConnectionEntry
	for _, e := range entries {
		if e.Pid == pid {
			result = append(result, e)
		}
	}
	return result
}

// ── NtQuerySystemInformation handle enumeration ────────────────────────────
// (moved from detail.go when detail.go was deleted in Phase 3)

var (
	ntdll                        = windows.NewLazySystemDLL("ntdll.dll")
	procNtQuerySystemInformation = ntdll.NewProc("NtQuerySystemInformation")
)

const (
	systemExtendedHandleInformation = 64
	statusBufferTooSmall            = 0xC0000023
	statusInfoLengthMismatch        = 0xC0000004
)

// systemHandleTableEntryEx matches SYSTEM_HANDLE_TABLE_ENTRY_EX.
type systemHandleTableEntryEx struct {
	Object                uintptr
	UniqueProcessId       uintptr
	HandleValue           uintptr
	GrantedAccess         uint32
	CreatorBackTraceIndex uint16
	ObjectTypeIndex       uint16
	HandleAttributes      uint32
	Reserved              uint32
}

type systemHandleInformationEx struct {
	NumberOfHandles uintptr
	Reserved        uintptr
	Handles         [1]systemHandleTableEntryEx
}

// querySystemHandleEntries calls NtQuerySystemInformation with
// SystemExtendedHandleInformation and returns all handle entries.
func querySystemHandleEntries() ([]systemHandleTableEntryEx, error) {
	bufSize := 64 * 1024
	buf := make([]byte, bufSize)
	var returnLen uint32

	for tries := 0; tries < 3; tries++ {
		r1, _, err := procNtQuerySystemInformation.Call(
			systemExtendedHandleInformation,
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(bufSize),
			uintptr(unsafe.Pointer(&returnLen)),
		)
		if r1 == 0 { // NTSTATUS == 0 means SUCCESS
			info := (*systemHandleInformationEx)(unsafe.Pointer(&buf[0]))
			count := info.NumberOfHandles
			if count == 0 {
				return nil, nil
			}
			entries := unsafe.Slice(&info.Handles[0], count)
			result := make([]systemHandleTableEntryEx, count)
			copy(result, entries)
			return result, nil
		}
		if r1 == statusBufferTooSmall || r1 == statusInfoLengthMismatch {
			bufSize = int(returnLen) + 4096
			buf = make([]byte, bufSize)
			continue
		}
		return nil, fmt.Errorf("NtQuerySystemInformation failed: NTSTATUS 0x%X (err=%v)", r1, err)
	}
	return nil, fmt.Errorf("NtQuerySystemInformation failed after retries")
}

// ── 网络枚举 ─────────────────────────────────────────────────────────

// netEndpointToConnEntry 将 kernel/net.NetWorkEndpointItem 转换为 ConnectionEntry。
// NetWorkEndpointItem 的 Local/Remote 格式为 "addr:port"（IPv4）或 "[addr]:port"（IPv6）。
func netEndpointToConnEntry(item kernnet.NetWorkEndpointItem) ConnectionEntry {
	entry := ConnectionEntry{
		Protocol: item.Protocol,
		State:    item.ReadableState,
	}
	if host, portStr, err := net.SplitHostPort(item.Local); err == nil {
		entry.LocalAddr = host
		if port, err := strconv.ParseUint(portStr, 10, 16); err == nil {
			entry.LocalPort = uint16(port)
		}
	} else {
		entry.LocalAddr = item.Local // fallback: keep full string
	}
	if host, portStr, err := net.SplitHostPort(item.Remote); err == nil {
		entry.RemoteAddr = host
		if port, err := strconv.ParseUint(portStr, 10, 16); err == nil {
			entry.RemotePort = uint16(port)
		}
	} else {
		entry.RemoteAddr = item.Remote // fallback: keep full string
	}
	return entry
}
