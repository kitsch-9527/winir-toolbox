package process

// ProcessStatus 表示进程的运行时状态。
type ProcessStatus int

const (
	StatusAlive        ProcessStatus = iota // 进程在采集时正常
	StatusExited                            // 进程在 list 后退出
	StatusAccessDenied                      // 权限不足
	StatusPidReused                         // PID 被新进程重用（CreateTime 不匹配）
)

// ProcessBasicInfo 是进程的基本信息，由 process.list 采集器产出。
// 运行时状态字段（Status/CreateTimeRaw/*Err）通过 `json:"-"` 排除，不输出到 JSON。
type ProcessBasicInfo struct {
	// ── 身份（来自 NtQuerySystemInformation，零 OpenProcess）──
	Pid        uint32 `json:"pid"         desc:"进程 ID"`
	Ppid       uint32 `json:"ppid"        desc:"父进程 ID"`
	SessionId  uint32 `json:"session_id"  desc:"会话 ID"`
	Name       string `json:"name"        desc:"进程名"`
	CreateTime string `json:"create_time" desc:"进程创建时间"`

	// ── 性能（两快照 CPU，零 OpenProcess）──
	CpuPercent     float32 `json:"cpu_percent"      desc:"CPU 使用率"`
	WorkingSetKB   uint64  `json:"working_set_kb"   desc:"工作集大小 (KB)"`
	PrivateBytesKB uint64  `json:"private_bytes_kb" desc:"私有工作集 (KB)"`

	// ── 路径与命令行（OpenProcess × 1 per PID）──
	Path        string `json:"path"         desc:"进程完整路径"`
	CommandLine string `json:"command_line" desc:"命令行"`

	// ── 用户（OpenProcessToken × 1 per PID）──
	UserName string `json:"user_name" desc:"进程启动用户"`

	// ── 运行时状态字段（不输出到 JSON，仅运行时使用）──
	Status        ProcessStatus `json:"-"` // Alive / Exited / AccessDenied / PidReused
	CreateTimeRaw int64         `json:"-"` // Unix epoch seconds（SystemProcessInfo 精度），用于回绕校验
	PathErr       string        `json:"-"` // Path 采集失败的日志
	CmdLineErr    string        `json:"-"` // CommandLine 采集失败的日志
	UserErr       string        `json:"-"` // UserName 采集失败的日志
}

// ── ProcessModulesInfo ──────────────────────────────────────────────

// ProcessModulesInfo 是进程模块信息，由 process.modules 采集器产出。
type ProcessModulesInfo struct {
	Pid     uint32       `json:"pid"`
	Modules []ModuleInfo `json:"modules"`
	Err     string       `json:"err,omitempty"`
}

// ModuleInfo 表示一个加载的模块。
type ModuleInfo struct {
	Name string `json:"name" desc:"模块名"`
	Path string `json:"path" desc:"模块完整路径"`
	Base string `json:"base" desc:"基址 (hex)"`
	Size string `json:"size,omitempty" desc:"模块大小"`
}

// ── ProcessConnectionsInfo ──────────────────────────────────────────

// ProcessConnectionsInfo 是进程网络连接信息，由 process.connections 采集器产出。
type ProcessConnectionsInfo struct {
	Pid         uint32            `json:"pid"`
	Connections []ConnectionEntry `json:"connections"`
	// Err 记录部分枚举失败（如 TCP/UDP 表之一不可读）。空 = 完整枚举。
	Err string `json:"err,omitempty"`
}

// ConnectionEntry 表示一个网络连接。
type ConnectionEntry struct {
	Protocol   string `json:"protocol"    desc:"协议 (TCP/UDP)"`
	LocalAddr  string `json:"local_addr"  desc:"本地地址"`
	LocalPort  uint16 `json:"local_port"  desc:"本地端口"`
	RemoteAddr string `json:"remote_addr" desc:"远程地址"`
	RemotePort uint16 `json:"remote_port" desc:"远程端口"`
	State      string `json:"state"       desc:"连接状态 (ESTABLISHED/LISTEN 等)"`
	// 内部 PID 用于缓存过滤，不序列化（PID 在父结构中）
	Pid uint32 `json:"-"`
}

// ── ProcessFileInfo ─────────────────────────────────────────────────

// ProcessFileInfo 是进程文件信息，由 process.fileinfo 采集器产出。
type ProcessFileInfo struct {
	Pid         uint32 `json:"pid"`
	Path        string `json:"path"`
	Size        int64  `json:"size,omitempty"`
	Company     string `json:"company,omitempty"`
	Description string `json:"description,omitempty"`
	Version     string `json:"version,omitempty"`
	IconFile    string `json:"icon_file,omitempty"`
	Err         string `json:"err,omitempty"`
}

// ── ProcessSignatureInfo ────────────────────────────────────────────

// ProcessSignatureInfo 是进程签名信息，由 process.signature 采集器产出。
type ProcessSignatureInfo struct {
	Pid       uint32 `json:"pid"`
	Path      string `json:"path"`
	SHA1      string `json:"sha1"`
	Signer    string `json:"signer,omitempty"     desc:"签名者"`
	IsValid   bool   `json:"is_valid"              desc:"签名是否有效"`
	TimeStamp string `json:"timestamp,omitempty"  desc:"签名时间戳"`
	Err       string `json:"err,omitempty"`
}

// ── ProcessTokenInfo ────────────────────────────────────────────────

// ProcessTokenInfo 是进程权限信息，由 process.token 采集器产出。
type ProcessTokenInfo struct {
	Pid            uint32           `json:"pid"`
	UserName       string           `json:"user_name"        desc:"用户名"`
	UserSID        string           `json:"user_sid"         desc:"用户 SID"`
	IsElevated     bool             `json:"is_elevated"      desc:"是否提权"`
	IntegrityLevel string           `json:"integrity_level"  desc:"完整性级别 (Low/Medium/High/System)"`
	Privileges     []PrivilegeEntry `json:"privileges,omitempty" desc:"权限列表"`
	Err            string           `json:"err,omitempty"`
}

// PrivilegeEntry 表示一个权限条目。
type PrivilegeEntry struct {
	Name       string `json:"name"       desc:"权限名"`
	Attributes string `json:"attributes" desc:"状态 (Enabled/Disabled)"`
}

// ── HandleEntry ─────────────────────────────────────────────────────

// HandleEntry 表示进程打开的一个句柄（由 ProcessCache.GetHandles 产出）。
type HandleEntry struct {
	HandleId      uint64 `json:"handle_id" desc:"句柄值"`
	Type          string `json:"type" desc:"句柄类型（File/Key/Process/Thread/Event/Mutant）"`
	Name          string `json:"name,omitempty" desc:"句柄对象名称"`
	GrantedAccess string `json:"granted_access,omitempty" desc:"授予的访问权限"`
}

// ── ProcessThreadsInfo ──────────────────────────────────────────────

// ProcessThreadsInfo 是进程线程信息，由 process_threads builtin 产出。
type ProcessThreadsInfo struct {
	Pid     uint32        `json:"pid"`
	Threads []ThreadEntry `json:"threads"`
	Err     string        `json:"err,omitempty"`
}

// ThreadEntry 表示一个线程。
type ThreadEntry struct {
	ThreadId     uint32 `json:"tid"         desc:"线程 ID"`
	OwnerPid     uint32 `json:"owner_pid"   desc:"所属进程 ID"`
	BasePriority int32  `json:"base_pri"    desc:"基础优先级"`
}

// ── ProcessHandlesInfo ──────────────────────────────────────────────

// ProcessHandlesInfo 是进程句柄表，由 process_handles builtin 产出。
type ProcessHandlesInfo struct {
	Pid     uint32        `json:"pid"`
	Handles []HandleEntry `json:"handles"`
	Err     string        `json:"err,omitempty"`
}

// ── ProcessOpenFilesInfo ────────────────────────────────────────────

// ProcessOpenFilesInfo 是进程打开文件信息（有名字的句柄子集），由 process_openfiles 产出。
type ProcessOpenFilesInfo struct {
	Pid   uint32          `json:"pid"`
	Files []OpenFileEntry `json:"files"`
	Err   string          `json:"err,omitempty"`
}

// OpenFileEntry 表示进程打开的一个命名文件。
type OpenFileEntry struct {
	Path string `json:"path" desc:"文件完整路径"`
	Fd   string `json:"fd,omitempty" desc:"句柄值 (hex)"`
}

// ── ProcessEnvInfo ──────────────────────────────────────────────────

// ProcessEnvInfo 是进程 PEB 环境块，由 process_env 产出。
type ProcessEnvInfo struct {
	Pid  uint32        `json:"pid"`
	Vars []EnvVarEntry `json:"vars"`
	Err  string        `json:"err,omitempty"`
}

// EnvVarEntry 表示一个环境变量。
type EnvVarEntry struct {
	Name  string `json:"name"  desc:"变量名"`
	Value string `json:"value" desc:"变量值"`
}

// ── ProcessProtectionInfo ───────────────────────────────────────────

// ProcessProtectionInfo 是进程保护级别（PPL，Win8.1+），由 process_protection 产出。
type ProcessProtectionInfo struct {
	Pid       uint32 `json:"pid"`
	Protected bool   `json:"protected"        desc:"是否受保护进程"`
	Level     string `json:"level,omitempty"  desc:"保护级别"`
	Type      string `json:"type,omitempty"   desc:"保护类型"`
	Signer    string `json:"signer,omitempty" desc:"签名者类型"`
	Err       string `json:"err,omitempty"`
}

// ── ProcessMemoryInfo ───────────────────────────────────────────────

// ProcessMemoryInfo 是进程内存区域表（用户态 VirtualQueryEx 只读枚举），由 process_memory 产出。
type ProcessMemoryInfo struct {
	Pid       uint32              `json:"pid"`
	Regions   []MemoryRegionEntry `json:"regions"`
	Truncated bool                `json:"truncated,omitempty" desc:"区域数超 max_regions 截断"`
	Err       string              `json:"err,omitempty"`
}

// MemoryRegionEntry 表示一个内存区域。
type MemoryRegionEntry struct {
	Base    string `json:"base"    desc:"区域基址 (hex)"`
	Size    string `json:"size"    desc:"区域大小（字节）"`
	State   string `json:"state"   desc:"状态 (commit/reserve/free)"`
	Protect string `json:"protect" desc:"保护属性 (rw/r/rx/rwx/... )"`
	Type    string `json:"type"    desc:"类型 (private/mapped/image)"`
}

// ── WindowTableInfo ─────────────────────────────────────────────────

// WindowTableInfo 是全局顶层窗口表，由 process_windows 产出。
type WindowTableInfo struct {
	Windows []WindowEntry `json:"windows"`
	Err     string        `json:"err,omitempty"`
}

// WindowEntry 表示一个顶层窗口。
type WindowEntry struct {
	Hwnd      string `json:"hwnd"        desc:"窗口句柄 (hex)"`
	Title     string `json:"title"       desc:"窗口标题"`
	ClassName string `json:"class_name"  desc:"窗口类名"`
	Visible   bool   `json:"visible"     desc:"是否可见"`
	Pid       uint32 `json:"pid"         desc:"所属进程 ID"`
	Tid       uint32 `json:"tid"         desc:"所属线程 ID"`
	Rect      string `json:"rect"        desc:"矩形 (left,top,right,bottom)"`
}
