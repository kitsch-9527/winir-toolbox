package software

import (
	"testing"

	"golang.org/x/sys/windows/registry"
)

func TestScanRegistryView_ReadsEntries(t *testing.T) {
	root := registry.CURRENT_USER
	testRoot := `Software\winirtest_software\TestScanApp`

	rk, _, err := registry.CreateKey(registry.CURRENT_USER, testRoot, registry.CREATE_SUB_KEY|registry.SET_VALUE)
	if err != nil {
		t.Fatalf("failed to create test root key: %v", err)
	}
	rk.Close()
	t.Cleanup(func() { registry.DeleteKey(registry.CURRENT_USER, testRoot) })

	sk, _, err := registry.CreateKey(root, testRoot+`\TestAppSubkey`, registry.SET_VALUE)
	if err != nil {
		t.Fatalf("failed to create test subkey: %v", err)
	}
	if err := sk.SetStringValue("DisplayName", "Test App"); err != nil {
		t.Fatalf("SetStringValue DisplayName: %v", err)
	}
	if err := sk.SetStringValue("DisplayVersion", "1.0.0"); err != nil {
		t.Fatalf("SetStringValue DisplayVersion: %v", err)
	}
	if err := sk.SetStringValue("Publisher", "Test Corp"); err != nil {
		t.Fatalf("SetStringValue Publisher: %v", err)
	}
	if err := sk.SetStringValue("InstallDate", "20240615"); err != nil {
		t.Fatalf("SetStringValue InstallDate: %v", err)
	}
	if err := sk.SetDWordValue("EstimatedSize", 1024); err != nil {
		t.Fatalf("SetDWordValue EstimatedSize: %v", err)
	}
	if err := sk.SetStringValue("InstallSource", "C:\\setup.msi"); err != nil {
		t.Fatalf("SetStringValue InstallSource: %v", err)
	}
	if err := sk.SetStringValue("UninstallString", "C:\\uninstall.exe"); err != nil {
		t.Fatalf("SetStringValue UninstallString: %v", err)
	}
	sk.Close()

	entries, err := ScanRegistryView(root, testRoot, registry.QUERY_VALUE, "32-bit")
	if err != nil {
		t.Fatalf("ScanRegistryView failed: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	e := entries[0]
	if e.Name != "Test App" {
		t.Errorf("Name = %q, want %q", e.Name, "Test App")
	}
	if e.Version != "1.0.0" {
		t.Errorf("Version = %q, want %q", e.Version, "1.0.0")
	}
	if e.Publisher != "Test Corp" {
		t.Errorf("Publisher = %q, want %q", e.Publisher, "Test Corp")
	}
	if e.Installed != "2024-06-15" {
		t.Errorf("Installed = %q, want %q", e.Installed, "2024-06-15")
	}
	if e.SizeKB != 1024 {
		t.Errorf("SizeKB = %d, want %d", e.SizeKB, 1024)
	}
	if e.Arch != "32-bit" {
		t.Errorf("Arch = %q, want %q", e.Arch, "32-bit")
	}
	if e.SubKey == "" {
		t.Error("SubKey should not be empty")
	}
}

func TestScanRegistryView_EmptyPath(t *testing.T) {
	_, err := ScanRegistryView(registry.LOCAL_MACHINE, `Nonexistent\Path\Guaranteed\Missing`, registry.QUERY_VALUE, "64-bit")
	if err == nil {
		t.Error("expected error for nonexistent path")
	}
}

func TestFilterEntry_SystemComponent(t *testing.T) {
	entry := &SoftwareEntry{SystemComponent: true}
	if !FilterEntry(entry, false) {
		return
	}
	t.Error("FilterEntry with SystemComponent=true should return false")
}

func TestFilterEntry_EmptyName(t *testing.T) {
	entry := &SoftwareEntry{Name: ""}
	if !FilterEntry(entry, false) {
		return
	}
	t.Error("FilterEntry with empty DisplayName should return false")
}

func TestFilterEntry_ReleaseType(t *testing.T) {
	tests := []struct {
		name        string
		releaseType string
	}{
		{"Security Update", "Security Update"},
		{"Update Rollup", "Update Rollup"},
		{"Hotfix", "Hotfix"},
		{"Update", "Update"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry := &SoftwareEntry{Name: "KB123456", ReleaseType: tt.releaseType}
			if !FilterEntry(entry, false) {
				return
			}
			t.Errorf("FilterEntry with ReleaseType=%q should return false", tt.releaseType)
		})
	}
}

func TestFilterEntry_IsMinorUpdate(t *testing.T) {
	entry := &SoftwareEntry{Name: "KB123456", IsMinorUpdate: true}
	if !FilterEntry(entry, false) {
		return
	}
	t.Error("FilterEntry with IsMinorUpdate=true should return false")
}

func TestFilterEntry_KeepNormalApp(t *testing.T) {
	entry := &SoftwareEntry{Name: "7-Zip 22.01"}
	if !FilterEntry(entry, false) {
		t.Error("FilterEntry with normal app name should return true")
	}
}

func TestFilterEntry_ParentKeyName(t *testing.T) {
	entry := &SoftwareEntry{Name: "Update for MyApp", ParentKeyName: "{AB1234}"}
	if !FilterEntry(entry, false) {
		return
	}
	t.Error("FilterEntry with ParentKeyName should return false")
}

func TestFilterEntry_AllFlag(t *testing.T) {
	entry := &SoftwareEntry{
		Name:            "KB123456",
		SystemComponent: true,
		ReleaseType:     "Update",
		IsMinorUpdate:   true,
		ParentKeyName:   "{AB1234}",
	}
	if FilterEntry(entry, true) {
		return
	}
	t.Error("FilterEntry with all=true should keep everything")
}

func TestFormatInstallDate(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"20240115", "2024-01-15"},
		{"20231201", "2023-12-01"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := FormatInstallDate(tt.input)
			if got != tt.expected {
				t.Errorf("FormatInstallDate(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestFormatInstallDate_Invalid(t *testing.T) {
	tests := []string{"", "abc", "202401", "2024-01-15"}
	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			got := FormatInstallDate(input)
			if got != input {
				t.Errorf("FormatInstallDate(%q) = %q, want original string back", input, got)
			}
		})
	}
}

func TestListInstalled_RealRegistry(t *testing.T) {
	entries, err := ListInstalled(false)
	if err != nil {
		t.Fatalf("ListInstalled(false) failed: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("expected at least one installed software entry")
	}
	for _, e := range entries {
		if e.Name == "" || e.Name == "-" {
			t.Errorf("entry with empty Name (SubKey=%q)", e.SubKey)
		}
		if e.Arch != "32-bit" && e.Arch != "64-bit" {
			t.Errorf("unexpected Arch %q for entry %q", e.Arch, e.Name)
		}
	}
}

func TestListInstalled_AllReturnsMore(t *testing.T) {
	filtered, err := ListInstalled(false)
	if err != nil {
		t.Fatalf("ListInstalled(false) failed: %v", err)
	}
	all, err := ListInstalled(true)
	if err != nil {
		t.Fatalf("ListInstalled(true) failed: %v", err)
	}
	if len(all) < len(filtered) {
		t.Errorf("ListInstalled(true)=%d, ListInstalled(false)=%d; expected all >= filtered", len(all), len(filtered))
	}
}
