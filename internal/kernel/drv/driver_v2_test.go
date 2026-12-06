package drv

import (
	"testing"
)

func TestGetDriversV2_ReturnsEntries(t *testing.T) {
	entries, err := GetDriversV2()
	if err != nil {
		t.Fatalf("GetDriversV2() failed: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("GetDriversV2() returned empty slice")
	}
	t.Logf("GetDriversV2: %d entries", len(entries))
}

func TestGetDriversV2_BasicFields(t *testing.T) {
	entries, err := GetDriversV2()
	if err != nil {
		t.Fatalf("GetDriversV2() failed: %v", err)
	}

	// First entry (usually ntoskrnl.exe) must have basic fields
	e := entries[0]
	if e.Name == "" {
		t.Error("DriverEntry.Name is empty")
	}
	if e.Path == "" {
		t.Error("DriverEntry.Path is empty")
	}
	if e.Base == "" {
		t.Error("DriverEntry.Base is empty")
	}
	t.Logf("Driver[0]: Name=%q Path=%q Base=%s Size=%d", e.Name, e.Path, e.Base, e.Size)
}

func TestGetDriversV2_HasFileInfo(t *testing.T) {
	entries, err := GetDriversV2()
	if err != nil {
		t.Fatalf("GetDriversV2() failed: %v", err)
	}

	var hasSize bool
	for _, e := range entries {
		if e.Size > 0 {
			hasSize = true
			if e.Company == "" {
				t.Logf("Warning: %s has Size>0 but Company empty", e.Name)
			}
			if e.Version == "" {
				t.Logf("Warning: %s has Size>0 but Version empty", e.Name)
			}
			break
		}
	}
	if !hasSize {
		t.Error("No driver entry has Size>0")
	}
}

func TestGetDriversV2_NtoskrnlFields(t *testing.T) {
	entries, err := GetDriversV2()
	if err != nil {
		t.Fatalf("GetDriversV2() failed: %v", err)
	}

	// Spot-check ntoskrnl.exe (first entry typically)
	for _, e := range entries {
		if e.Name == "ntoskrnl.exe" {
			t.Logf("ntoskrnl.exe: Company=%q Version=%q", e.Company, e.Version)
			if e.Company == "" {
				t.Log("ntoskrnl.exe: Company is empty (may be stripped)")
			}
			if e.Version == "" {
				t.Log("ntoskrnl.exe: Version is empty (may be stripped)")
			}
			break
		}
	}
}
