//go:build windows

package wmi

import "time"

// BIOS is the information that the WMI class Win32_BIOS reports.
type BIOS struct {
	// Manufacturer is the name of the maker of the board.
	Manufacturer string `wmi:"Manufacturer"`
	// Name is the name of the BIOS.
	Name string `wmi:"Name"`
	// Version is the version of the BIOS.
	Version string `wmi:"Version"`
	// SerialNumber is the serial number of the BIOS.
	SerialNumber string `wmi:"SerialNumber"`
	// ReleaseDate is the date on which the BIOS was released.
	ReleaseDate time.Time `wmi:"ReleaseDate"`
	// SMBIOSBIOSVersion is the version string of SMBIOS.
	SMBIOSBIOSVersion string `wmi:"SMBIOSBIOSVersion"`
}

// ComputerSystem is the information that the WMI class Win32_ComputerSystem reports.
type ComputerSystem struct {
	// Manufacturer is the name of the maker of the computer.
	Manufacturer string `wmi:"Manufacturer"`
	// Model is the model of the computer.
	Model string `wmi:"Model"`
	// SystemType is the kind of computer, such as "x64-based PC".
	SystemType string `wmi:"SystemType"`
	// TotalPhysicalMemory is the size of the memory in bytes.
	TotalPhysicalMemory uint64 `wmi:"TotalPhysicalMemory"`
	// NumberOfProcessors is the number of physical processors.
	NumberOfProcessors uint32 `wmi:"NumberOfProcessors"`
	// NumberOfLogicalProcessors is the number of logical processors.
	NumberOfLogicalProcessors uint32 `wmi:"NumberOfLogicalProcessors"`
	// Domain is the domain that the computer belongs to.
	Domain string `wmi:"Domain"`
	// PartOfDomain reports whether the computer belongs to a domain.
	PartOfDomain bool `wmi:"PartOfDomain"`
}

// Processor is the information that the WMI class Win32_Processor reports.
type Processor struct {
	// Name is the name of the processor.
	Name string `wmi:"Name"`
	// Manufacturer is the maker of the processor.
	Manufacturer string `wmi:"Manufacturer"`
	// MaxClockSpeed is the highest clock speed of the processor in MHz.
	MaxClockSpeed uint32 `wmi:"MaxClockSpeed"`
	// CurrentClockSpeed is the clock speed of the processor in MHz.
	CurrentClockSpeed uint32 `wmi:"CurrentClockSpeed"`
	// CoreCount is the number of physical cores.
	CoreCount uint32 `wmi:"NumberOfCores"`
	// ThreadCount is the number of logical processors.
	ThreadCount uint32 `wmi:"NumberOfLogicalProcessors"`
	// L2CacheSize is the size of the second-level cache in kilobytes.
	L2CacheSize uint32 `wmi:"L2CacheSize"`
	// L3CacheSize is the size of the third-level cache in kilobytes.
	L3CacheSize uint32 `wmi:"L3CacheSize"`
	// Architecture is the architecture of the processor: 0 for x86, 1 for
	// MIPS, 2 for Alpha, 3 for PowerPC, 5 for ARM, 6 for ia64 and 9 for x64.
	Architecture uint16 `wmi:"Architecture"`
}

// PhysicalMemory is the information that the WMI class Win32_PhysicalMemory reports for one module.
type PhysicalMemory struct {
	// BankLabel names the slot of the module.
	BankLabel string `wmi:"BankLabel"`
	// Capacity is the size of the module in bytes.
	Capacity uint64 `wmi:"Capacity"`
	// Speed is the speed of the module in MHz.
	Speed uint32 `wmi:"Speed"`
	// MemoryType is the kind of memory: 0 unknown, 1 other, 2 DRAM, 3
	// synchronous, 4 cache, 5 ECC, 6 EDO, 7 DDR, 8 DDR2, 9 DDR3 and 10 DDR4.
	MemoryType uint32 `wmi:"MemoryType"`
	// Manufacturer is the maker of the module.
	Manufacturer string `wmi:"Manufacturer"`
	// PartNumber is the part number of the module.
	PartNumber string `wmi:"PartNumber"`
	// SerialNumber is the serial number of the module.
	SerialNumber string `wmi:"SerialNumber"`
}

// DiskDrive is the information that the WMI class Win32_DiskDrive reports.
type DiskDrive struct {
	// Model is the model of the drive.
	Model string `wmi:"Model"`
	// InterfaceType is the interface of the drive, such as IDE, SATA or SCSI.
	InterfaceType string `wmi:"InterfaceType"`
	// MediaType is the kind of medium, such as "Fixed hard disk media".
	MediaType string `wmi:"MediaType"`
	// Size is the size of the drive in bytes.
	Size uint64 `wmi:"Size"`
	// Partitions is the number of partitions on the drive.
	Partitions uint32 `wmi:"Partitions"`
	// BytesPerSector is the size of a sector in bytes.
	BytesPerSector uint32 `wmi:"BytesPerSector"`
	// SerialNumber is the serial number of the drive.
	SerialNumber string `wmi:"SerialNumber"`
}

// LogicalDisk is the information that the WMI class Win32_LogicalDisk reports.
type LogicalDisk struct {
	// DeviceID is the letter of the drive, such as "C:".
	DeviceID string `wmi:"DeviceID"`
	// FileSystem is the file system, such as NTFS or FAT32.
	FileSystem string `wmi:"FileSystem"`
	// Size is the size of the volume in bytes.
	Size uint64 `wmi:"Size"`
	// FreeSpace is the space that is free on the volume in bytes.
	FreeSpace uint64 `wmi:"FreeSpace"`
	// VolumeName is the label of the volume.
	VolumeName string `wmi:"VolumeName"`
	// VolumeSerialNumber is the serial number of the volume.
	VolumeSerialNumber string `wmi:"VolumeSerialNumber"`
	// DriveType is the kind of drive: 0 unknown, 1 no root directory, 2
	// removable, 3 local, 4 network, 5 CD-ROM and 6 RAM disk.
	DriveType uint32 `wmi:"DriveType"`
}

// NetworkAdapter is the information that the WMI class Win32_NetworkAdapter reports.
type NetworkAdapter struct {
	// Name is the name of the adapter.
	Name string `wmi:"Name"`
	// MACAddress is the hardware address of the adapter.
	MACAddress string `wmi:"MACAddress"`
	// AdapterType is the kind of adapter, such as "Ethernet 802.3".
	AdapterType string `wmi:"AdapterType"`
	// Speed is the speed of the adapter in bits per second.
	Speed uint64 `wmi:"Speed"`
	// NetEnabled reports whether Windows enabled the adapter.
	NetEnabled bool `wmi:"NetEnabled"`
	// Manufacturer is the maker of the adapter.
	Manufacturer string `wmi:"Manufacturer"`
	// ProductName is the product name of the adapter.
	ProductName string `wmi:"ProductName"`
}

// OperatingSystem is the information that the WMI class Win32_OperatingSystem reports.
type OperatingSystem struct {
	// Caption is the name of the system, such as "Microsoft Windows 11 Pro".
	Caption string `wmi:"Caption"`
	// Version is the version of the system.
	Version string `wmi:"Version"`
	// BuildNumber is the build number of the system.
	BuildNumber string `wmi:"BuildNumber"`
	// OSArchitecture is the architecture of the system, such as "64-bit".
	OSArchitecture string `wmi:"OSArchitecture"`
	// InstallDate is the date on which the system was installed.
	InstallDate time.Time `wmi:"InstallDate"`
	// LastBootUpTime is the time at which the system started last.
	LastBootUpTime time.Time `wmi:"LastBootUpTime"`
	// RegisteredUser is the user that the system is registered to.
	RegisteredUser string `wmi:"RegisteredUser"`
	// SerialNumber is the serial number of the system.
	SerialNumber string `wmi:"SerialNumber"`
}

// VideoController is the information that the WMI class Win32_VideoController reports.
type VideoController struct {
	// Name is the name of the controller.
	Name string `wmi:"Name"`
	// AdapterRAM is the size of the memory of the controller in bytes.
	AdapterRAM uint64 `wmi:"AdapterRAM"`
	// DriverVersion is the version of the driver.
	DriverVersion string `wmi:"DriverVersion"`
	// VideoProcessor describes the processor of the controller.
	VideoProcessor string `wmi:"VideoProcessor"`
	// VideoModeDescription describes the current display mode.
	VideoModeDescription string `wmi:"VideoModeDescription"`
	// CurrentRefreshRate is the refresh rate in Hz.
	CurrentRefreshRate uint32 `wmi:"CurrentRefreshRate"`
}

// QueryBIOS returns the information of the class Win32_BIOS.
func (s *Session) QueryBIOS() ([]BIOS, error) {
	var result []BIOS
	err := s.QueryStruct("SELECT * FROM Win32_BIOS", &result)
	return result, err
}

// QueryComputerSystem returns the information of the class Win32_ComputerSystem.
func (s *Session) QueryComputerSystem() ([]ComputerSystem, error) {
	var result []ComputerSystem
	err := s.QueryStruct("SELECT * FROM Win32_ComputerSystem", &result)
	return result, err
}

// QueryProcessor returns the information of the class Win32_Processor.
func (s *Session) QueryProcessor() ([]Processor, error) {
	var result []Processor
	err := s.QueryStruct("SELECT * FROM Win32_Processor", &result)
	return result, err
}

// QueryPhysicalMemory returns the information of the class Win32_PhysicalMemory.
func (s *Session) QueryPhysicalMemory() ([]PhysicalMemory, error) {
	var result []PhysicalMemory
	err := s.QueryStruct("SELECT * FROM Win32_PhysicalMemory", &result)
	return result, err
}

// QueryDiskDrive returns the information of the class Win32_DiskDrive.
func (s *Session) QueryDiskDrive() ([]DiskDrive, error) {
	var result []DiskDrive
	err := s.QueryStruct("SELECT * FROM Win32_DiskDrive", &result)
	return result, err
}

// QueryLogicalDisk returns the information of the class Win32_LogicalDisk.
func (s *Session) QueryLogicalDisk() ([]LogicalDisk, error) {
	var result []LogicalDisk
	err := s.QueryStruct("SELECT * FROM Win32_LogicalDisk", &result)
	return result, err
}

// QueryNetworkAdapter returns the information of the class Win32_NetworkAdapter.
func (s *Session) QueryNetworkAdapter() ([]NetworkAdapter, error) {
	var result []NetworkAdapter
	err := s.QueryStruct("SELECT * FROM Win32_NetworkAdapter", &result)
	return result, err
}

// QueryOperatingSystem returns the information of the class Win32_OperatingSystem.
func (s *Session) QueryOperatingSystem() ([]OperatingSystem, error) {
	var result []OperatingSystem
	err := s.QueryStruct("SELECT * FROM Win32_OperatingSystem", &result)
	return result, err
}

// QueryVideoController returns the information of the class Win32_VideoController.
func (s *Session) QueryVideoController() ([]VideoController, error) {
	var result []VideoController
	err := s.QueryStruct("SELECT * FROM Win32_VideoController", &result)
	return result, err
}
