package system

import (
	"testing"
	"time"
)

func TestGetInfo_NoError(t *testing.T) {
	info, err := GetInfo()
	if err != nil {
		t.Fatalf("GetInfo() returned error: %v", err)
	}
	if info == nil {
		t.Fatal("GetInfo() returned nil Info")
	}
}

func TestGetInfo_BasicFieldsNonEmpty(t *testing.T) {
	info, err := GetInfo()
	if err != nil {
		t.Fatal(err)
	}
	if info.OSVersion == "" {
		t.Error("OSVersion is empty")
	}
	if info.ComputerName == "" {
		t.Error("ComputerName is empty")
	}
	if info.OSArchitecture == "" {
		t.Error("OSArchitecture is empty")
	}
}

func TestGetInfo_ProcessorCountPositive(t *testing.T) {
	info, err := GetInfo()
	if err != nil {
		t.Fatal(err)
	}
	if info.ProcessorCount <= 0 {
		t.Errorf("ProcessorCount = %d, want > 0", info.ProcessorCount)
	}
}

func TestGetInfo_MemoryReasonable(t *testing.T) {
	info, err := GetInfo()
	if err != nil {
		t.Fatal(err)
	}
	if info.TotalPhysicalMemMB <= 0 {
		t.Errorf("TotalPhysicalMemMB = %d, want > 0", info.TotalPhysicalMemMB)
	}
	if info.TotalVirtualMemMB <= 0 {
		t.Errorf("TotalVirtualMemMB = %d, want > 0", info.TotalVirtualMemMB)
	}
}

func TestGetInfo_OSNameNotEmpty(t *testing.T) {
	info, err := GetInfo()
	if err != nil {
		t.Fatal(err)
	}
	if info.OSName == "" {
		t.Error("OSName is empty; registry read may have failed")
	}
}

func TestGetInfo_BootTimeRFC3339(t *testing.T) {
	info, err := GetInfo()
	if err != nil {
		t.Fatal(err)
	}
	if info.SystemBootTime == "" {
		t.Fatal("SystemBootTime is empty")
	}
	_, err = time.Parse(time.RFC3339, info.SystemBootTime)
	if err != nil {
		t.Errorf("SystemBootTime %q is not RFC3339: %v", info.SystemBootTime, err)
	}
}

func TestGetInfo_TimeZoneNotEmpty(t *testing.T) {
	info, err := GetInfo()
	if err != nil {
		t.Fatal(err)
	}
	if info.TimeZone == "" {
		t.Error("TimeZone is empty")
	}
}

func TestGetInfo_SystemLocaleNotEmpty(t *testing.T) {
	info, err := GetInfo()
	if err != nil {
		t.Fatal(err)
	}
	if info.SystemLocale == "" {
		t.Error("SystemLocale is empty")
	}
}

func TestGetInfo_ConcurrentSafe(t *testing.T) {
	done := make(chan struct{})
	for i := 0; i < 5; i++ {
		go func() {
			info, err := GetInfo()
			if err != nil {
				t.Errorf("GetInfo() error: %v", err)
			}
			if info == nil {
				t.Error("GetInfo() returned nil")
			}
			done <- struct{}{}
		}()
	}
	for i := 0; i < 5; i++ {
		<-done
	}
}
