package fs

import (
	"errors"
	"strings"
	"testing"
)

// ── Mock VSS Provider ──────────────────────────────────────────────────

// mockVSSProvider implements VSSProvider for testing.
type mockVSSProvider struct {
	createCount  int
	closeCount   int
	getPathCalls []string // records original paths passed to GetPath

	createErr  error
	getPathErr error
	closeErr   error

	// snapshotID 由 SnapshotID() 返回（供 NewVSSSnapshotByID/SnapshotID 测试）。
	snapshotID string

	// getPathResults maps original path -> snapshot path.
	// If nil or path not found, returns original path as-is.
	getPathResults map[string]string
}

func (m *mockVSSProvider) SnapshotID() string {
	return m.snapshotID
}

func (m *mockVSSProvider) Create() error {
	m.createCount++
	if m.createErr != nil {
		return m.createErr
	}
	return nil
}

func (m *mockVSSProvider) GetPath(original string) (string, error) {
	m.getPathCalls = append(m.getPathCalls, original)
	if m.getPathErr != nil {
		return "", m.getPathErr
	}
	if p, ok := m.getPathResults[original]; ok {
		return p, nil
	}
	return original, nil // default passthrough
}

func (m *mockVSSProvider) Close() error {
	m.closeCount++
	return m.closeErr
}

// ── VSSSnapshot Tests ──────────────────────────────────────────────────

func TestVSSSnapshot_CreateAndClose(t *testing.T) {
	mock := &mockVSSProvider{}
	vss := NewVSSSnapshotWithProvider(mock)
	vss.SetDrive("C:")

	if err := vss.Create(); err != nil {
		t.Fatalf("Create() failed: %v", err)
	}
	if mock.createCount != 1 {
		t.Errorf("Create called %d times, want 1", mock.createCount)
	}

	if err := vss.Close(); err != nil {
		t.Fatalf("Close() failed: %v", err)
	}
	if mock.closeCount != 1 {
		t.Errorf("Close called %d times, want 1", mock.closeCount)
	}
}

func TestVSSSnapshot_Create_NoDrive(t *testing.T) {
	mock := &mockVSSProvider{}
	vss := NewVSSSnapshotWithProvider(mock)
	// Not calling SetDrive — Create should fail
	if err := vss.Create(); err == nil {
		t.Error("expected error when drive is not set")
	}
	if mock.createCount != 0 {
		t.Errorf("Create should not be called when drive is unset, called %d times", mock.createCount)
	}
}

func TestVSSSnapshot_CloseSafeWithoutCreate(t *testing.T) {
	mock := &mockVSSProvider{}
	vss := NewVSSSnapshotWithProvider(mock)
	// Close without Create should be safe (no-op)
	if err := vss.Close(); err != nil {
		t.Errorf("Close() without Create should succeed: %v", err)
	}
	if mock.closeCount != 0 {
		t.Errorf("Close on provider should not be called when Create was not called")
	}
}

func TestVSSSnapshot_GetPath(t *testing.T) {
	mock := &mockVSSProvider{
		getPathResults: map[string]string{
			`C:\file.txt`: `\\?\GLOBALROOT\Device\HarddiskVolumeShadowCopy1\file.txt`,
		},
	}
	vss := NewVSSSnapshotWithProvider(mock)
	vss.SetDrive("C:")
	vss.Create()

	path, err := vss.GetPath(`C:\file.txt`)
	if err != nil {
		t.Fatalf("GetPath failed: %v", err)
	}
	want := `\\?\GLOBALROOT\Device\HarddiskVolumeShadowCopy1\file.txt`
	if path != want {
		t.Errorf("GetPath = %q, want %q", path, want)
	}
}

func TestVSSSnapshot_GetPath_ProviderError(t *testing.T) {
	mock := &mockVSSProvider{
		getPathErr: errors.New("mapping failed"),
	}
	vss := NewVSSSnapshotWithProvider(mock)
	vss.SetDrive("C:")
	vss.Create()

	_, err := vss.GetPath(`C:\file.txt`)
	if err == nil {
		t.Error("expected error from provider")
	}
}

func TestVSSSnapshot_Close_PropagatesError(t *testing.T) {
	mock := &mockVSSProvider{
		closeErr: errors.New("cleanup failed"),
	}
	vss := NewVSSSnapshotWithProvider(mock)
	vss.SetDrive("C:")
	vss.Create()

	err := vss.Close()
	if err == nil {
		t.Error("expected error from Close to propagate")
	}
}

func TestVSSSnapshot_SetDrive_Normalizes(t *testing.T) {
	mock := &mockVSSProvider{}
	vss := NewVSSSnapshotWithProvider(mock)

	vss.SetDrive(`C:\`)
	vss.Create()
	if vss.drive != "C:" {
		t.Errorf("drive = %q, want %q", vss.drive, "C:")
	}
}

// ── parseVSSAdminCreateOutput Tests ────────────────────────────────────

func TestParseVSSAdminCreateOutput(t *testing.T) {
	output := `vssadmin 1.1 - Volume Shadow Copy Service administrative command-line tool
(C) Copyright 2001-2013 Microsoft Corp.

Successfully created shadow copy
    Shadow Copy ID: {45a1f2b3-1234-5678-9abc-def012345678}
    Shadow Copy Volume Name: \\?\GLOBALROOT\Device\HarddiskVolumeShadowCopy42`

	id, path, err := parseVSSAdminCreateOutput(output)
	if err != nil {
		t.Fatalf("parseVSSAdminCreateOutput: %v", err)
	}
	if id != "{45a1f2b3-1234-5678-9abc-def012345678}" {
		t.Errorf("snapshotID = %q, want %q", id, "{45a1f2b3-1234-5678-9abc-def012345678}")
	}
	if path != `\\?\GLOBALROOT\Device\HarddiskVolumeShadowCopy42` {
		t.Errorf("snapshotPath = %q, want %q", path, `\\?\GLOBALROOT\Device\HarddiskVolumeShadowCopy42`)
	}
}

func TestParseVSSAdminCreateOutput_ChineseLocale(t *testing.T) {
	output := `vssadmin 1.1 - 卷影复制服务管理命令行工具
版权所有 (C) 2001-2013 Microsoft Corp.

已成功创建卷影副本
    影复制 ID: {aabbccdd-1234-5678-9012-345678901234}
    影复制卷名称: \\?\GLOBALROOT\Device\HarddiskVolumeShadowCopy7`

	id, path, err := parseVSSAdminCreateOutput(output)
	if err != nil {
		t.Fatalf("parseVSSAdminCreateOutput: %v", err)
	}
	if id != "{aabbccdd-1234-5678-9012-345678901234}" {
		t.Errorf("snapshotID = %q, want %q", id, "{aabbccdd-1234-5678-9012-345678901234}")
	}
	if path != `\\?\GLOBALROOT\Device\HarddiskVolumeShadowCopy7` {
		t.Errorf("snapshotPath = %q, want %q", path, `\\?\GLOBALROOT\Device\HarddiskVolumeShadowCopy7`)
	}
}

func TestParseVSSAdminCreateOutput_NoMatch(t *testing.T) {
	_, _, err := parseVSSAdminCreateOutput("no vssadmin output here")
	if err == nil {
		t.Error("expected error for non-matching output")
	}
}

func TestParseVSSAdminCreateOutput_PartialUUID(t *testing.T) {
	_, _, err := parseVSSAdminCreateOutput("Shadow Copy ID: {invalid-uuid}")
	if err == nil {
		t.Error("expected error for malformed UUID")
	}
}

// ── Helper Function Tests ──────────────────────────────────────────────

func TestNormalizeDrive(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"C:", "C:"},
		{"C:\\", "C:"},
		{"D:", "D:"},
		{"D:\\", "D:"},
		{"c:", "c:"},
	}

	for _, tt := range tests {
		got := normalizeDrive(tt.input)
		if got != tt.want {
			t.Errorf("normalizeDrive(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestGetVolumeRoot(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{`C:\Windows\System32`, `C:\`},
		{`D:\data`, `D:\`},
		{`relative/path`, ``},
	}
	for _, tt := range tests {
		got := getVolumeRoot(tt.input)
		if got != tt.want {
			t.Errorf("getVolumeRoot(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

// ── VSS By-ID Recovery Tests () ────────────────────────────────────

func TestNewVSSSnapshotByID_MockProvider(t *testing.T) {
	const id = "{45a1f2b3-1234-5678-9abc-def012345678}"
	mock := &mockVSSProvider{
		snapshotID: id,
		getPathResults: map[string]string{
			`C:\file.txt`: `\\?\GLOBALROOT\Device\HarddiskVolumeShadowCopy3\file.txt`,
		},
	}

	vss, err := NewVSSSnapshotByID(id, `C:\`, mock)
	if err != nil {
		t.Fatalf("NewVSSSnapshotByID: %v", err)
	}
	if vss.drive != "C:" {
		t.Errorf("drive = %q, want %q", vss.drive, "C:")
	}
	if vss.SnapshotID() != id {
		t.Errorf("SnapshotID = %q, want %q", vss.SnapshotID(), id)
	}

	path, err := vss.GetPath(`C:\file.txt`)
	if err != nil {
		t.Fatalf("GetPath: %v", err)
	}
	want := `\\?\GLOBALROOT\Device\HarddiskVolumeShadowCopy3\file.txt`
	if path != want {
		t.Errorf("GetPath = %q, want %q", path, want)
	}
	if len(mock.getPathCalls) != 1 {
		t.Errorf("GetPath called %d times, want 1", len(mock.getPathCalls))
	}

	// 恢复的快照 Close 应释放底层 provider
	if err := vss.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if mock.closeCount != 1 {
		t.Errorf("Close called %d times, want 1", mock.closeCount)
	}
}

func TestNewVSSSnapshotByID_EmptyID(t *testing.T) {
	_, err := NewVSSSnapshotByID("", "C:", &mockVSSProvider{})
	if err == nil {
		t.Error("expected error for empty id")
	}
}

func TestParseVSSAdminListShadows_Found(t *testing.T) {
	output := `vssadmin 1.1 - Volume Shadow Copy Service administrative command-line tool
(C) Copyright 2001-2013 Microsoft Corp.

Contents of shadow copy set ID: {a1b2c3d4-1111-2222-3333-444455556666}
   Contained 2 shadow copies at creation time: 6/29/2024 10:14:22 AM
      Shadow Copy ID: {45a1f2b3-1234-5678-9abc-def012345678}
         Original Volume: (C:)\\
         Shadow Copy Volume: \\?\GLOBALROOT\Device\HarddiskVolumeShadowCopy42
         Originating Machine: MACHINE
         Service Machine: MACHINE
      Shadow Copy ID: {aabbccdd-1234-5678-9012-345678901234}
         Original Volume: (C:)\\
         Shadow Copy Volume: \\?\GLOBALROOT\Device\HarddiskVolumeShadowCopy7
         Originating Machine: MACHINE
         Service Machine: MACHINE`

	path, err := parseVSSAdminListShadows(output, "{aabbccdd-1234-5678-9012-345678901234}")
	if err != nil {
		t.Fatalf("parseVSSAdminListShadows: %v", err)
	}
	want := `\\?\GLOBALROOT\Device\HarddiskVolumeShadowCopy7`
	if path != want {
		t.Errorf("snapshotPath = %q, want %q", path, want)
	}
}

func TestParseVSSAdminListShadows_NotFound(t *testing.T) {
	_, err := parseVSSAdminListShadows("no shadow devices here", "{deadbeef-1111-2222-3333-444455556666}")
	if err == nil {
		t.Error("expected error for id not present in output")
	}
}

// vssadmin list shadows 输出随系统语言本地化（中文系统为"卷影副本 ID:"等标签）。
// 解析必须与 parseVSSAdminCreateOutput 一样 locale 无关——只依赖 UUID 与设备名正则。
func TestParseVSSAdminListShadows_ChineseLocale(t *testing.T) {
	output := `vssadmin 1.1 - 卷影复制服务管理命令行工具
版权所有 (C) 2001-2013 Microsoft Corp.

卷影复制集 ID: {a1b2c3d4-1111-2222-3333-444455556666} 的内容
   创建时包含 2 个卷影副本: 2024/6/29 10:14:22
      卷影副本 ID: {45a1f2b3-1234-5678-9abc-def012345678}
         原始卷: (C:)\\
         卷影副本卷: \\?\GLOBALROOT\Device\HarddiskVolumeShadowCopy42
         源计算机: MACHINE
         服务计算机: MACHINE
      卷影副本 ID: {aabbccdd-1234-5678-9012-345678901234}
         原始卷: (C:)\\
         卷影副本卷: \\?\GLOBALROOT\Device\HarddiskVolumeShadowCopy7`

	path, err := parseVSSAdminListShadows(output, "{aabbccdd-1234-5678-9012-345678901234}")
	if err != nil {
		t.Fatalf("parseVSSAdminListShadows (Chinese locale): %v", err)
	}
	want := `\\?\GLOBALROOT\Device\HarddiskVolumeShadowCopy7`
	if path != want {
		t.Errorf("snapshotPath = %q, want %q", path, want)
	}
}

func TestParseVSSAdminShadows_Enumerate(t *testing.T) {
	output := `vssadmin 1.1 - 卷影复制服务管理命令行工具
版权所有 (C) 2001-2013 Microsoft Corp.

卷影复制集 ID: {a1b2c3d4-1111-2222-3333-444455556666} 的内容
   创建时包含 2 个卷影副本: 2024/6/29 10:14:22
      卷影副本 ID: {45a1f2b3-1234-5678-9abc-def012345678}
         原始卷: (C:)\\
         卷影副本卷: \\?\GLOBALROOT\Device\HarddiskVolumeShadowCopy42
         源计算机: MACHINE
      卷影副本 ID: {aabbccdd-1234-5678-9012-345678901234}
         原始卷: (C:)\\
         卷影副本卷: \\?\GLOBALROOT\Device\HarddiskVolumeShadowCopy7
`
	shadows := parseVSSAdminShadows(output)
	if len(shadows) != 2 {
		t.Fatalf("len(shadows) = %d, want 2 (got %v)", len(shadows), shadows)
	}
	if shadows[0].ID != "{45a1f2b3-1234-5678-9abc-def012345678}" {
		t.Errorf("shadows[0].ID = %q", shadows[0].ID)
	}
	if shadows[0].DevicePath != `\\?\GLOBALROOT\Device\HarddiskVolumeShadowCopy42` {
		t.Errorf("shadows[0].DevicePath = %q", shadows[0].DevicePath)
	}
	if shadows[0].Volume != "C:" {
		t.Errorf("shadows[0].Volume = %q, want C:", shadows[0].Volume)
	}
	if shadows[1].ID != "{aabbccdd-1234-5678-9012-345678901234}" {
		t.Errorf("shadows[1].ID = %q", shadows[1].ID)
	}
	if shadows[1].DevicePath != `\\?\GLOBALROOT\Device\HarddiskVolumeShadowCopy7` {
		t.Errorf("shadows[1].DevicePath = %q", shadows[1].DevicePath)
	}
}

func TestParseVSSAdminShadows_VolumeGUIDNotShadowID(t *testing.T) {
	// 真实 vssadmin 输出：Original Volume 行含 "\\?\Volume{guid}"——卷 GUID 是 UUID
	// 形态，必须与快照 ID 区分（卷 GUID 不应开新快照，Volume 字段应正确提取）。
	output := `Contents of shadow copy set ID: {e49edd63-6524-4890-bc52-2fe8c68ab69a}
   Contained 1 shadow copies at creation time: 8/14/2026 8:33:01 PM
      Shadow Copy ID: {845921ac-cff8-41a9-9736-885db5a82809}
         Original Volume: (C:)\\?\Volume{6b025cbd-1f6f-4816-bbf5-95cb382894c0}\
         Shadow Copy Volume: \\?\GLOBALROOT\Device\HarddiskVolumeShadowCopy3
         Originating Machine: EXAMPLE-HOST
`
	shadows := parseVSSAdminShadows(output)
	if len(shadows) != 1 {
		t.Fatalf("len(shadows) = %d, want 1 (volume GUID must not create shadow)", len(shadows))
	}
	if shadows[0].ID != "{845921ac-cff8-41a9-9736-885db5a82809}" {
		t.Errorf("shadows[0].ID = %q, want shadow ID (not volume GUID)", shadows[0].ID)
	}
	if shadows[0].DevicePath != `\\?\GLOBALROOT\Device\HarddiskVolumeShadowCopy3` {
		t.Errorf("shadows[0].DevicePath = %q", shadows[0].DevicePath)
	}
	if shadows[0].Volume != "C:" {
		t.Errorf("shadows[0].Volume = %q, want C:", shadows[0].Volume)
	}
}

func TestParseVSSAdminShadows_OrphanSetHeader(t *testing.T) {
	// set 头 UUID 无设备路径 → 应从结果剔除（不产实际快照）。
	output := `Shadow Copy Set ID: {a1b2c3d4-1111-2222-3333-444455556666}
   Shadow Copy ID: {45a1f2b3-1234-5678-9abc-def012345678}
      Shadow Copy Volume: \\?\GLOBALROOT\Device\HarddiskVolumeShadowCopy5
`
	shadows := parseVSSAdminShadows(output)
	if len(shadows) != 1 {
		t.Fatalf("len(shadows) = %d, want 1 (set header UUID excluded)", len(shadows))
	}
	if shadows[0].ID != "{45a1f2b3-1234-5678-9abc-def012345678}" {
		t.Errorf("shadows[0].ID = %q", shadows[0].ID)
	}
}

func TestVSSAdminDeleteCmd_Build(t *testing.T) {
	// vssadminDeleteCmd 已内联进 runVSSAdmin（strings.Fields 拆分命令串）。
	// 验证拆分语义：delete shadows /shadow=<id> /quiet → 正确参数序列。
	got := strings.Fields("delete shadows /shadow={45a1f2b3-1234-5678-9abc-def012345678} /quiet")
	want := []string{"delete", "shadows", "/shadow={45a1f2b3-1234-5678-9abc-def012345678}", "/quiet"}
	if len(got) != len(want) {
		t.Fatalf("fields = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("fields[%d] = %q, want %q (full: %v)", i, got[i], want[i], got)
		}
	}
}

func TestVSSDeleteByID_EmptyID(t *testing.T) {
	err := VSSDeleteByID("")
	if err == nil {
		t.Error("expected error for empty id")
	}
}
