package system

import (
	"testing"
)

func TestGetHardware_NoError(t *testing.T) {
	hw, err := GetHardware()
	if err != nil {
		t.Fatalf("GetHardware() returned error: %v", err)
	}
	if hw == nil {
		t.Fatal("GetHardware() returned nil")
	}
}

func TestGetHardware_CPUInfo(t *testing.T) {
	hw, err := GetHardware()
	if err != nil {
		t.Fatal(err)
	}
	if hw.CPU == nil {
		t.Fatal("CPU is nil")
	}
	if hw.CPU.Name == "" {
		t.Error("CPU.Name is empty")
	}
	if hw.CPU.Manufacturer == "" {
		t.Error("CPU.Manufacturer is empty")
	}
	if hw.CPU.Cores <= 0 {
		t.Errorf("CPU.Cores = %d, want > 0", hw.CPU.Cores)
	}
	if hw.CPU.LogicalCores <= 0 {
		t.Errorf("CPU.LogicalCores = %d, want > 0", hw.CPU.LogicalCores)
	}
	if hw.CPU.SpeedMHz <= 0 {
		t.Errorf("CPU.SpeedMHz = %f, want > 0", hw.CPU.SpeedMHz)
	}
}

func TestGetHardware_BIOSInfo(t *testing.T) {
	hw, err := GetHardware()
	if err != nil {
		t.Fatal(err)
	}
	if hw.BIOS == nil {
		t.Fatal("BIOS is nil")
	}
	if hw.BIOS.Vendor == "" {
		t.Error("BIOS.Vendor is empty")
	}
	if hw.BIOS.Version == "" {
		t.Error("BIOS.Version is empty")
	}
}

func TestGetHardware_MotherboardInfo(t *testing.T) {
	hw, err := GetHardware()
	if err != nil {
		t.Fatal(err)
	}
	if hw.Motherboard == nil {
		t.Fatal("Motherboard is nil")
	}
	if hw.Motherboard.Vendor == "" {
		t.Error("Motherboard.Vendor is empty")
	}
	if hw.Motherboard.Model == "" {
		t.Error("Motherboard.Model is empty")
	}
}

func TestGetHardware_MemoryNotEmpty(t *testing.T) {
	hw, err := GetHardware()
	if err != nil {
		t.Fatal(err)
	}
	if len(hw.Memory) == 0 {
		t.Error("Memory is empty; expected at least one memory module")
		return
	}
	if hw.Memory[0].SizeMB == 0 {
		t.Error("First memory module SizeMB is 0, expected > 0")
	}
}

func TestGetHardware_GPUInfo(t *testing.T) {
	hw, err := GetHardware()
	if err != nil {
		t.Fatal(err)
	}
	if len(hw.GPU) == 0 {
		t.Error("GPU is empty; expected at least one GPU")
		return
	}
	if hw.GPU[0].Name == "" {
		t.Error("First GPU Name is empty")
	}
}

func TestGetHardware_DiskInfo(t *testing.T) {
	hw, err := GetHardware()
	if err != nil {
		t.Fatal(err)
	}
	if len(hw.Disk) == 0 {
		t.Error("Disk is empty; expected at least one disk")
		return
	}
	if hw.Disk[0].Model == "" {
		t.Error("First disk Model is empty")
	}
	if hw.Disk[0].SizeGB == 0 {
		t.Error("First disk SizeGB is 0, expected > 0")
	}
}
