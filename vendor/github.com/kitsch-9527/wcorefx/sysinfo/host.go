//go:build windows

package sysinfo

import (
	"strings"
	"time"
)

// HostInfo describes the computer and its Windows installation.
type HostInfo struct {
	// Product is the edition of Windows as Windows names it, such as
	// "Windows 10 Pro" or "Windows Server 2022 Standard".
	Product string
	// Version is the version of Windows.
	Version Version
	// DisplayVersion is the name of the Windows feature update, such as
	// "22H2". It is empty on versions that do not have feature updates.
	DisplayVersion string
	// Architecture is the architecture of the processor.
	Architecture Architecture
	// MachineID is the GUID that Windows assigned to the computer when it
	// was installed. It is empty when the registry does not have it.
	MachineID string
	// BootTime is the time at which the system was started.
	BootTime time.Time
}

// Host returns information about the computer and its Windows installation.
func Host() (HostInfo, error) {
	version, err := OSVersion()
	if err != nil {
		return HostInfo{}, err
	}
	bootTime, err := BootTime()
	if err != nil {
		return HostInfo{}, err
	}

	currentVersion, err := openRegistryKey64(currentVersionKey)
	if err != nil {
		return HostInfo{}, err
	}
	defer currentVersion.Close()

	product, err := registryString(currentVersion, "ProductName")
	if err != nil {
		return HostInfo{}, err
	}
	// The registry still names Windows 10 on Windows 11.
	if version.Major == 10 && version.Build >= windows11Build {
		product = strings.Replace(product, "Windows 10", "Windows 11", 1)
	}
	// The name of the feature update is in DisplayVersion since 20H2 and
	// in ReleaseId before.
	displayVersion := optionalRegistryString(currentVersion, "DisplayVersion")
	if displayVersion == "" {
		displayVersion = optionalRegistryString(currentVersion, "ReleaseId")
	}

	cryptography, err := openRegistryKey64(cryptographyKey)
	if err != nil {
		return HostInfo{}, err
	}
	defer cryptography.Close()

	return HostInfo{
		Product:        product,
		Version:        version,
		DisplayVersion: displayVersion,
		Architecture:   CPUArchitecture(),
		MachineID:      optionalRegistryString(cryptography, "MachineGuid"),
		BootTime:       bootTime,
	}, nil
}

const (
	// windows11Build is the first build number of Windows 11.
	windows11Build = 22000
	// currentVersionKey holds the description of the Windows installation.
	currentVersionKey = `SOFTWARE\Microsoft\Windows NT\CurrentVersion`
	// cryptographyKey holds the identifier that Windows assigned to the
	// computer.
	cryptographyKey = `SOFTWARE\Microsoft\Cryptography`
)
