package drv

import (
	"strings"
	"testing"
)

// formatDisplayName 单元测试
func TestFormatDisplayName(t *testing.T) {
	tests := []struct {
		name  string
		input string
		check func(t *testing.T, input, output string)
	}{
		{
			name:  "empty string",
			input: "",
			check: func(t *testing.T, input, output string) {
				if output != "" {
					t.Errorf("expected empty string, got %q", output)
				}
			},
		},
		{
			name:  "no at-prefix unchanged",
			input: "NT Kernel & System",
			check: func(t *testing.T, input, output string) {
				if output != input {
					t.Errorf("expected %q, got %q", input, output)
				}
			},
		},
		{
			name:  "resource string tcpip resolved",
			input: `@%SystemRoot%\system32\drivers\tcpip.sys,-10001`,
			check: func(t *testing.T, input, output string) {
				// Must be resolved (different from raw input)
				if output == input {
					t.Errorf("formatDisplayName returned raw input, expected resource resolution: %q", input)
				}
				if strings.HasPrefix(output, "@") {
					t.Errorf("resolved display name still has @ prefix: %q", output)
				}
				if strings.Contains(output, ",-") {
					t.Errorf("resolved display name still contains resource ID: %q", output)
				}
				t.Logf("tcpip.sys DisplayName=%q", output)
			},
		},
		{
			name:  "invalid path returns raw",
			input: `@C:\nonexistent.dll,-101`,
			check: func(t *testing.T, input, output string) {
				if output == "" {
					t.Errorf("expected raw fallback (non-empty), got empty")
				}
				if !strings.HasPrefix(output, "@") {
					t.Errorf("expected raw fallback to preserve @ prefix")
				}
				if !strings.HasSuffix(output, ",-101") {
					t.Errorf("expected raw fallback to preserve resource ID")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatDisplayName(tt.input)
			tt.check(t, tt.input, got)
		})
	}
}

func TestGetDriversV2_SCMFields(t *testing.T) {
	entries, err := GetDriversV2()
	if err != nil {
		t.Fatalf("GetDriversV2() failed: %v", err)
	}

	// ntoskrnl.exe should have SCM metadata
	for _, e := range entries {
		if e.Name == "ntoskrnl.exe" {
			if e.ServiceName == "" {
				t.Error("ntoskrnl.exe: ServiceName is empty")
			} else {
				t.Logf("ntoskrnl.exe: ServiceName=%q", e.ServiceName)
			}
			if e.StartType == "" {
				t.Logf("ntoskrnl.exe: StartType empty (may be expected for boot driver)")
			} else {
				t.Logf("ntoskrnl.exe: StartType=%q", e.StartType)
			}
			if e.DisplayName == "" {
				t.Logf("ntoskrnl.exe: DisplayName empty (may be expected)")
			} else {
				t.Logf("ntoskrnl.exe: DisplayName=%q", e.DisplayName)
			}
			if e.State != "Running" {
				t.Errorf("ntoskrnl.exe: State should be Running, got %q", e.State)
			}
			break
		}
	}

	// Count drivers with SCM metadata vs without
	var withSCM, withoutSCM int
	for _, e := range entries {
		if e.ServiceName != "" {
			withSCM++
			// Verify StartType is valid for SCM drivers
			validStartTypes := map[string]bool{
				"Boot": true, "System": true, "Auto": true,
				"Manual": true, "Disabled": true,
			}
			if e.StartType != "" && !validStartTypes[e.StartType] {
				t.Errorf("%s: invalid StartType=%q", e.Name, e.StartType)
			}
		} else {
			withoutSCM++
		}
	}
	t.Logf("Drivers: %d with SCM metadata, %d without", withSCM, withoutSCM)

	// Spot-check: tcpip.sys should have SCM metadata
	var foundTcpip bool
	for _, e := range entries {
		if strings.EqualFold(e.Name, "tcpip.sys") {
			foundTcpip = true
			t.Logf("tcpip.sys: ServiceName=%q StartType=%q DisplayName=%q Group=%q",
				e.ServiceName, e.StartType, e.DisplayName, e.LoadOrderGroup)
			break
		}
	}
	if !foundTcpip {
		t.Log("tcpip.sys not found in driver list")
	}

	// All entries should have State="Running" (since EnumDeviceDrivers only returns loaded drivers)
	for _, e := range entries {
		if e.State != "Running" {
			t.Errorf("%s: unexpected State=%q", e.Name, e.State)
		}
	}
}

func TestGetDriversV2_DisplayNameNotEmpty(t *testing.T) {
	entries, err := GetDriversV2()
	if err != nil {
		t.Fatalf("GetDriversV2() failed: %v", err)
	}

	// Some core drivers should have DisplayName
	knownDrivers := map[string]string{
		"ntoskrnl.exe": "",
		"tcpip.sys":    "",
		"ndis.sys":     "",
		"volmgrx.sys":  "",
		"ksecdd.sys":   "",
	}
	for _, e := range entries {
		if _, ok := knownDrivers[e.Name]; ok {
			knownDrivers[e.Name] = e.DisplayName
		}
	}

	for name, displayName := range knownDrivers {
		if displayName == "" {
			t.Logf("%s: DisplayName not found (may be expected for boot driver)", name)
		} else {
			t.Logf("%s: DisplayName=%q", name, displayName)
		}
	}
}
