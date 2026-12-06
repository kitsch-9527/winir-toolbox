package system

import (
	"fmt"
	"time"

	wxsec "github.com/kitsch-9527/wcorefx/security"
	wxos "github.com/kitsch-9527/wcorefx/sysinfo"
	"golang.org/x/sys/windows/registry"
)

// Info 包含系统信息。
type Info struct {
	OSName                 string `json:"os_name"`                   // 如 "Microsoft Windows 11 Pro"
	OSVersion              string `json:"os_version"`                // 如 "10.0.22621"
	OSBuild                string `json:"os_build"`                  // 如 "22621.1555"
	OSArchitecture         string `json:"os_architecture"`           // 如 "AMD64"
	ProcessorCount         int    `json:"processor_count"`           // 逻辑处理器数
	ProcessorArch          string `json:"processor_arch"`            // 如 "x64"
	TotalPhysicalMemMB     uint64 `json:"total_physical_mem_mb"`     // MB
	AvailablePhysicalMemMB uint64 `json:"available_physical_mem_mb"` // MB
	TotalVirtualMemMB      uint64 `json:"total_virtual_mem_mb"`      // MB
	AvailableVirtualMemMB  uint64 `json:"available_virtual_mem_mb"`  // MB
	ComputerName           string `json:"computer_name"`
	Domain                 string `json:"domain"`
	SystemBootTime         string `json:"system_boot_time"` // RFC3339 format
	SystemLocale           string `json:"system_locale"`
	TimeZone               string `json:"time_zone"`
	RegisteredUser         string `json:"registered_user"`
	RegisteredOrg          string `json:"registered_org"`
}

// GetInfo 使用 Windows API 收集系统信息。
func GetInfo() (*Info, error) {
	info := &Info{}

	// 1. OS version via RtlGetVersion
	getOSVersion(info)

	// 2. Registry: OS name, build, registered user/org
	readRegistryInfo(info)

	// 3. Processor count and architecture
	getProcessorInfo(info)

	// 4. Memory
	getMemoryInfo(info)

	// 5. Computer Name
	getComputerName(info)

	// 6. Domain
	getDomain(info)

	// 7. Boot time
	getBootTime(info)

	// 8. System locale
	getSystemLocale(info)

	// 9. Time zone
	tzName, _ := time.Now().Zone()
	info.TimeZone = tzName

	return info, nil
}

// getOSVersion fills OSVersion from wcorefx.
func getOSVersion(info *Info) {
	v, err := wxos.OSVersion()
	if err == nil {
		// Keep the numeric version ("10.0.22621"): Version.String() returns
		// the marketing name ("Windows 11"), which is a different contract.
		info.OSVersion = fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Build)
	}
}

// readRegistryInfo reads OS name, build, registered user/org from registry.
func readRegistryInfo(info *Info) {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE,
		`SOFTWARE\Microsoft\Windows NT\CurrentVersion`,
		registry.QUERY_VALUE)
	if err != nil {
		return
	}
	defer k.Close()

	if name, _, err := k.GetStringValue("ProductName"); err == nil {
		info.OSName = name
	}
	if build, _, err := k.GetStringValue("CurrentBuild"); err == nil {
		info.OSBuild = build
	}
	if ubr, _, err := k.GetIntegerValue("UBR"); err == nil {
		if info.OSBuild != "" {
			info.OSBuild = fmt.Sprintf("%s.%d", info.OSBuild, ubr)
		}
	}
	if user, _, err := k.GetStringValue("RegisteredOwner"); err == nil {
		info.RegisteredUser = user
	}
	if org, _, err := k.GetStringValue("RegisteredOrganization"); err == nil {
		info.RegisteredOrg = org
	}
}

// getProcessorInfo fills processor count and architecture.
func getProcessorInfo(info *Info) {
	cpu, err := wxos.CPU()
	if err != nil {
		return
	}

	info.ProcessorCount = cpu.LogicalProcessors

	switch cpu.Architecture {
	case wxos.AMD64:
		info.ProcessorArch = "x64"
		info.OSArchitecture = "AMD64"
	case wxos.Intel:
		info.ProcessorArch = "x86"
		info.OSArchitecture = "x86"
	case wxos.ARM64:
		info.ProcessorArch = "ARM64"
		info.OSArchitecture = "ARM64"
	case wxos.IA64:
		info.ProcessorArch = "IA64"
		info.OSArchitecture = "IA64"
	default:
		info.ProcessorArch = "Unknown"
		info.OSArchitecture = "Unknown"
	}
}

// getMemoryInfo fills memory information.
func getMemoryInfo(info *Info) {
	mem, err := wxos.Memory()
	if err != nil {
		return
	}

	const mib = 1024 * 1024
	info.TotalPhysicalMemMB = mem.Total / mib
	info.AvailablePhysicalMemMB = mem.Available / mib
	// Windows reports the committed memory against the commit limit, which
	// is physical memory plus the paging files.
	info.TotalVirtualMemMB = mem.CommitLimit / mib
	info.AvailableVirtualMemMB = (mem.CommitLimit - mem.CommitTotal) / mib
}

// getComputerName fills ComputerName.
func getComputerName(info *Info) {
	name, err := wxos.NetBIOSName()
	if err == nil {
		info.ComputerName = name
	}
}

// getDomain fills Domain from the domain join information.
func getDomain(info *Info) {
	dji, err := wxsec.DomainInfo()
	if err == nil {
		info.Domain = dji.Name
	}
}

// getBootTime fills SystemBootTime from the system boot time.
func getBootTime(info *Info) {
	bootTime, err := wxos.BootTime()
	if err == nil {
		info.SystemBootTime = bootTime.Format(time.RFC3339)
	}
}

// getSystemLocale fills SystemLocale from the system locale name.
func getSystemLocale(info *Info) {
	locale, err := wxos.LocaleName()
	if err == nil {
		info.SystemLocale = locale
	}
}
