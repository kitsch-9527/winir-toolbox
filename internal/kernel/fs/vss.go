package fs

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// ── VSS Mode ───────────────────────────────────────────────────────────

// VSSMode controls VSS snapshot usage for file copy operations.
type VSSMode int

const (
	// VSSOff — standard OS copy only, never triggers VSS.
	VSSOff VSSMode = iota
	// VSSFallback — try standard copy first, create VSS snapshot on failure and retry.
	VSSFallback
	// VSSAlways — always create VSS snapshot before copying.
	VSSAlways
)

// ── VSSProvider Interface ──────────────────────────────────────────────

// VSSProvider defines the interface for VSS snapshot operations.
// Implementations can use vssadmin.exe or be mocks for testing.
type VSSProvider interface {
	// Create creates a VSS snapshot for the configured drive.
	Create() error
	// GetPath returns the snapshot path for the given original file path.
	GetPath(original string) (string, error)
	// Close deletes the VSS snapshot and releases resources.
	Close() error
}

// snapshotIDer 可选接口：provider 暴露快照 id（vssAdminProvider 与 mock 实现）。
type snapshotIDer interface {
	SnapshotID() string
}

// ── VSSSnapshot ────────────────────────────────────────────────────────

// VSSSnapshot manages a VSS volume shadow copy lifecycle.
// Use NewVSSSnapshot or NewVSSSnapshotWithProvider to create.
type VSSSnapshot struct {
	provider VSSProvider
	drive    string
	created  bool // 标记是否已成功调用 Create
}

// NewVSSSnapshot creates a new VSSSnapshot backed by vssadmin.exe.
// Call SetDrive before Create to specify the target volume.
func NewVSSSnapshot() (*VSSSnapshot, error) {
	return &VSSSnapshot{
		provider: &vssAdminProvider{},
	}, nil
}

// NewVSSSnapshotWithProvider creates a VSSSnapshot with a specified provider
// (useful for injecting mocks in tests).
func NewVSSSnapshotWithProvider(p VSSProvider) *VSSSnapshot {
	return &VSSSnapshot{provider: p}
}

// SetDrive sets the volume drive to snapshot (e.g. "C:" or "C:\\").
// Must be called before Create.
func (v *VSSSnapshot) SetDrive(drive string) {
	v.drive = normalizeDrive(drive)
	if p, ok := v.provider.(*vssAdminProvider); ok {
		p.drive = v.drive
	}
}

// Create creates the VSS snapshot. SetDrive must have been called first.
func (v *VSSSnapshot) Create() error {
	if v.drive == "" {
		return fmt.Errorf("VSS snapshot: drive not set, call SetDrive first")
	}
	if err := v.provider.Create(); err != nil {
		return err
	}
	v.created = true
	return nil
}

// GetPath maps an original file path to its VSS snapshot path.
// Create must have been called first.
func (v *VSSSnapshot) GetPath(original string) (string, error) {
	return v.provider.GetPath(original)
}

// Close deletes the VSS snapshot. Safe to call even if Create was not called.
func (v *VSSSnapshot) Close() error {
	if !v.created {
		return nil
	}
	return v.provider.Close()
}

// SnapshotID 返回快照 id（vss_create builtin 返回给 star 持有；star 只持字符串 id）。
func (v *VSSSnapshot) SnapshotID() string {
	if s, ok := v.provider.(snapshotIDer); ok {
		return s.SnapshotID()
	}
	return ""
}

// ── vssadmin Provider ──────────────────────────────────────────────────

// vssAdminProvider implements VSSProvider by shelling out to vssadmin.exe.
type vssAdminProvider struct {
	snapshotID   string
	snapshotPath string // e.g. \\?\GLOBALROOT\Device\HarddiskVolumeShadowCopy42
	drive        string // e.g. "C:"
	created      bool
}

// vssAdminUUIDRe matches a VSS snapshot UUID like {xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx}.
// This format is locale-independent.
var vssAdminUUIDRe = regexp.MustCompile(`\{[0-9A-Fa-f]{8}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{12}\}`)

// vssAdminShadowRe matches the VSS shadow device name (locale-independent).
var vssAdminShadowRe = regexp.MustCompile(`HarddiskVolumeShadowCopy\d+`)

func (p *vssAdminProvider) Create() error {
	if p.created {
		return fmt.Errorf("VSS snapshot already created for drive %s", p.drive)
	}
	if p.drive == "" {
		return fmt.Errorf("cannot create VSS snapshot: drive not specified")
	}

	output, err := runVSSAdmin("create shadow /for=" + p.drive)
	if err != nil {
		return err
	}
	id, snapPath, err := parseVSSAdminCreateOutput(output)
	if err != nil {
		// create 已成功但解析失败：绝不能把快照留在机器上。拿到 UUID 就按 id
		// 尽力删除；连 UUID 都没有时只能报告可能残留，供操作者人工清理。
		if id != "" {
			if _, delErr := runVSSAdmin("delete shadows /shadow=" + id + " /quiet"); delErr != nil {
				return fmt.Errorf("%v; best-effort cleanup of shadow %s failed: %v", err, id, delErr)
			}
			return fmt.Errorf("%v; created shadow %s was deleted", err, id)
		}
		return fmt.Errorf("%v; a shadow may remain, check `vssadmin list shadows`", err)
	}

	p.snapshotID = id
	p.snapshotPath = snapPath
	p.created = true
	return nil
}

func (p *vssAdminProvider) GetPath(original string) (string, error) {
	if !p.created {
		return "", fmt.Errorf("VSS snapshot not yet created, call Create first")
	}

	vol := filepath.VolumeName(original)
	if vol == "" {
		return "", fmt.Errorf("cannot determine volume for path: %s", original)
	}

	rel := strings.TrimPrefix(original, vol)
	if !strings.HasPrefix(rel, "\\") {
		rel = "\\" + rel
	}
	return p.snapshotPath + rel, nil
}

func (p *vssAdminProvider) Close() error {
	if !p.created {
		return nil
	}

	if _, err := runVSSAdmin("delete shadows /shadow=" + p.snapshotID + " /quiet"); err != nil {
		return err
	}

	p.created = false
	return nil
}

// SnapshotID 实现 snapshotIDer：返回 create/list 解析出的快照 id。
func (p *vssAdminProvider) SnapshotID() string {
	return p.snapshotID
}

// parseVSSAdminCreateOutput extracts snapshot ID and device path from
// vssadmin create shadow output. Relies on UUID format and device name
// which are locale-independent, so works on English, Chinese, etc.
func parseVSSAdminCreateOutput(output string) (snapshotID, snapshotPath string, err error) {
	idMatch := vssAdminUUIDRe.FindString(output)
	if idMatch == "" {
		return "", "", fmt.Errorf("cannot find VSS snapshot UUID in vssadmin output:\n%s", output)
	}

	volMatch := vssAdminShadowRe.FindString(output)
	if volMatch == "" {
		// 返回已解析到的 id，供调用方按 id 清理刚创建的快照。
		return idMatch, "", fmt.Errorf("cannot find VSS snapshot volume name in vssadmin output:\n%s", output)
	}

	snapshotPath = `\\?\GLOBALROOT\Device\` + volMatch
	return idMatch, snapshotPath, nil
}

// ── VSS By-ID Recovery ──────────────────────────────────────────────────

// NewVSSSnapshotByID 按已知快照 id 恢复 VSSSnapshot（star 只能持字符串 id + 卷，
// 不能持 Go *VSSSnapshot；后续 vss_map 按 id 重建 provider）。
// provider 非 nil（测试注入 mock）时直接包装为已存在快照；nil 时经
// vssadmin list shadows 解析 id→设备路径（id 单独不能推出设备名）。
func NewVSSSnapshotByID(id, drive string, provider VSSProvider) (*VSSSnapshot, error) {
	if id == "" {
		return nil, fmt.Errorf("VSS snapshot: empty id")
	}
	drive = normalizeDrive(drive)
	if provider != nil {
		return &VSSSnapshot{provider: provider, drive: drive, created: true}, nil
	}
	snapshotPath, err := lookupShadowDevice(id)
	if err != nil {
		return nil, err
	}
	return &VSSSnapshot{
		provider: &vssAdminProvider{
			snapshotID:   id,
			snapshotPath: snapshotPath,
			drive:        drive,
			created:      true,
		},
		drive:   drive,
		created: true,
	}, nil
}

// VSSDeleteByID 按 id 直接删除快照（不映射路径；vssadmin delete shadows /shadow=<id> /quiet）。
func VSSDeleteByID(id string) error {
	if id == "" {
		return fmt.Errorf("vssadmin delete shadow: empty id")
	}
	if _, err := runVSSAdmin("delete shadows /shadow=" + id + " /quiet"); err != nil {
		return err
	}
	return nil
}

// vssAdminTimeout 是单次 vssadmin 命令的超时上限。无人监督现场：vssadmin 服务僵死
// （如 WMI 般挂起）是真实风险——超时后快速失败（VSS_UNAVAILABLE 降级）而非无限阻塞
// 卡死采集（对齐 internal/kernel/system WMI 超时修复）。
const vssAdminTimeout = 30 * time.Second

// runVSSAdmin 以超时执行 vssadmin 命令，返回 stdout。失败返回带命令与 stderr 的错误。
func runVSSAdmin(arg string) (string, error) {
	return runVSSAdminWithTimeout(arg, vssAdminTimeout)
}

// vssAdminExec 是 vssadmin 命令执行注入缝（对齐 vssAdminProvider/mock 缝）。生产执行
// vssadmin.exe 并捕获 stdout/stderr；测试可覆写为假挂起命令验证超时路径——不 spawn 真实
// vssadmin（避免触发杀软 AV/EDR 对「vssadmin create shadow」的拦截 + 本机 create 挂起 30s）。
var vssAdminExec = func(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "vssadmin", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%w\nstderr: %s", err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

// runVSSAdminWithTimeout 是可注入超时的变体（测试用短 timeout 验证超时路径）。
func runVSSAdminWithTimeout(arg string, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	out, err := vssAdminExec(ctx, strings.Fields(arg)...)
	if err != nil {
		return "", fmt.Errorf("vssadmin %s failed: %w", arg, err)
	}
	return out, nil
}

// lookupShadowDevice 经 vssadmin list shadows 查 id→设备路径（\\?\GLOBALROOT\Device\...）。
func lookupShadowDevice(id string) (string, error) {
	output, err := runVSSAdmin("list shadows")
	if err != nil {
		return "", err
	}
	return parseVSSAdminListShadows(output, id)
}

// parseVSSAdminListShadows 从 vssadmin list shadows 输出解析指定 id 的设备路径。
// 输出为多块：每个 "Shadow Copy ID: {uuid}" 后跟该快照的 "Shadow Copy Volume: ...Device\HarddiskVolumeShadowCopyN"。
// 解析 locale 无关：ID 行与设备行的标签随系统语言变化，但 UUID 与设备名固定。
// 不变量：设备行出现前的最近一个 UUID 行必是该快照自己的 ID（set 头 UUID 会被其
// 后的 shadow ID 覆盖），故只需跟踪最近 UUID，无需匹配 "Shadow Copy ID:" 标签文本。
func parseVSSAdminListShadows(output, id string) (string, error) {
	for _, s := range parseVSSAdminShadows(output) {
		if s.ID == id {
			return s.DevicePath, nil
		}
	}
	return "", fmt.Errorf("vssadmin list shadows: no device found for snapshot id %s", id)
}

// VSSShadowInfo 描述一个 VSS 快照（只读枚举，供诊断/审计/手动清理）。
type VSSShadowInfo struct {
	ID         string // {uuid}
	DevicePath string // \\?\GLOBALROOT\Device\HarddiskVolumeShadowCopyN
	Volume     string // 原卷（如 C:\；可能为空）
}

// VSSListShadows 枚举卷上全部 VSS 快照（vssadmin list shadows）。
// 无人监督现场崩溃残留快照的诊断入口——**只读，不自动删除**（无法可靠区分
// "本会话创建"与"系统原有/还原点"，自动清理有误删风险，宁多勿漏）。
func VSSListShadows() ([]VSSShadowInfo, error) {
	output, err := runVSSAdmin("list shadows")
	if err != nil {
		return nil, err
	}
	return parseVSSAdminShadows(output), nil
}

// parseVSSAdminShadows 解析 vssadmin list shadows 输出为全部快照列表。
// 复用 lookupShadowDevice 的 locale 无关不变量：每个 UUID 行开启一个快照，
// 其后最近的设备行归属该快照；原卷行（Volume 名称）就近关联。
func parseVSSAdminShadows(output string) []VSSShadowInfo {
	var shadows []VSSShadowInfo
	var cur *VSSShadowInfo
	for _, line := range strings.Split(output, "\n") {
		if m := vssAdminUUIDRe.FindString(line); m != "" {
			// 卷 GUID（形如 "\\?\Volume{guid}" 或 "(C:)\\?\Volume{guid}"）是卷标识，
			// 非快照 ID——不开启新快照，但提取卷名后继续。
			if strings.Contains(line, "Volume{") || strings.Contains(line, `\\?\Volume`) {
				if v := extractVolume(line); v != "" && cur != nil {
					cur.Volume = v
				}
				continue
			}
			// 新快照 ID 开启新快照（用索引取地址，避免 append realloc 后指针失效）
			shadows = append(shadows, VSSShadowInfo{ID: m})
			cur = &shadows[len(shadows)-1]
			continue
		}
		if cur == nil {
			continue
		}
		if m := vssAdminShadowRe.FindString(line); m != "" && cur.DevicePath == "" {
			cur.DevicePath = `\\?\GLOBALROOT\Device\` + m
			continue
		}
		// 卷名提取 locale 无关（"Original Volume:" 英文 / "原始卷:" 中文均含
		// "(X:)" 形态）；独立于 UUID 检测——中文样例卷行无 Volume{guid}。
		if v := extractVolume(line); v != "" && cur.Volume == "" {
			cur.Volume = v
		}
	}
	// 去掉没有设备路径的孤儿条目（set 头 UUID 不产实际快照）
	out := shadows[:0]
	for _, s := range shadows {
		if s.DevicePath != "" {
			out = append(out, s)
		}
	}
	return out
}

// extractVolume 从 "Original Volume: (C:)\\?\Volume{...}\" 行提取卷名（"C:"）。
func extractVolume(line string) string {
	// 形如 "(C:)\" 或 "(C:)\\?\Volume..."——取括号内首段
	i := strings.Index(line, "(")
	if i < 0 {
		return ""
	}
	j := strings.Index(line[i:], ")")
	if j < 0 {
		return ""
	}
	v := line[i+1 : i+j]
	if strings.HasSuffix(v, ":") {
		return v
	}
	return ""
}

// ── Helpers ────────────────────────────────────────────────────────────

// normalizeDrive ensures drive is in the canonical form "C:" (no trailing backslash).
func normalizeDrive(drive string) string {
	drive = strings.TrimSpace(drive)
	drive = strings.TrimRight(drive, "\\/")
	if !strings.HasSuffix(drive, ":") {
		drive = drive + ":"
	}
	return drive
}

// getVolumeRoot extracts the volume root from a path (e.g. "C:\" from "C:\Windows\System32").
// Returns empty string if volume cannot be determined.
func getVolumeRoot(path string) string {
	vol := filepath.VolumeName(path)
	if vol == "" {
		return ""
	}
	return vol + "\\"
}
