//go:build windows

package sysinfo

import (
	"fmt"

	"golang.org/x/sys/windows"
)

// Version is the version of the Windows NT kernel that the system runs.
type Version struct {
	// Major and Minor are the version of the kernel. Windows 10 and later
	// report 10.0.
	Major uint32
	Minor uint32
	// Build identifies the release within the version.
	Build uint32
	// ProductType reports whether the installation is a workstation or a
	// server.
	ProductType ProductType
}

// ProductType tells whether a Windows installation is a workstation or a
// server.
type ProductType uint8

const (
	// Workstation is a client installation of Windows.
	Workstation ProductType = 1
	// DomainController is a server that hosts a copy of Active Directory.
	DomainController ProductType = 2
	// Server is any other server installation.
	Server ProductType = 3
)

// String returns the name of the product type.
func (p ProductType) String() string {
	switch p {
	case Workstation:
		return "workstation"
	case DomainController:
		return "domain controller"
	case Server:
		return "server"
	}
	return fmt.Sprintf("ProductType(%d)", uint8(p))
}

// OSVersion returns the version of Windows that the system runs.
//
// The version is read from the kernel. Unlike the version that Windows
// reports to GetVersionEx, it is not changed by the compatibility settings
// of the executable.
func OSVersion() (Version, error) {
	info := windows.RtlGetVersion()
	// RtlGetVersion leaves the structure zeroed when it fails.
	if info.MajorVersion == 0 {
		return Version{}, fmt.Errorf("query Windows version: RtlGetVersion failed")
	}
	return Version{
		Major:       info.MajorVersion,
		Minor:       info.MinorVersion,
		Build:       info.BuildNumber,
		ProductType: ProductType(info.ProductType),
	}, nil
}

// releases maps the build number of a Windows feature update to the name of
// the feature update.
var releases = map[uint32]string{
	10240: "1507",
	10586: "1511",
	14393: "1607",
	15063: "1703",
	16299: "1709",
	17134: "1803",
	17763: "1809",
	18362: "1903",
	18363: "1909",
	19041: "2004",
	19042: "20H2",
	19043: "21H1",
	19044: "21H2",
	19045: "22H2",
	22000: "21H2",
	22621: "22H2",
	22631: "23H2",
	26100: "24H2",
	26200: "25H2",
}

// Release returns the name of the Windows feature update, such as "22H2",
// or the empty string for a build that this package does not know.
func (v Version) Release() string {
	return releases[v.Build]
}

// String returns the name that Microsoft gives the Windows version, such as
// "Windows 11" or "Windows Server 2022", or a string made from the version
// numbers for a version that it does not know.
//
// Windows 11 shares the version number 10.0 with Windows 10 and differs in
// the build number.
func (v Version) String() string {
	if v.ProductType != Workstation {
		return serverName(v)
	}
	switch {
	case v.Major == 10 && v.Build >= 22000:
		return "Windows 11"
	case v.Major == 10:
		return "Windows 10"
	case v.Major == 6 && v.Minor == 3:
		return "Windows 8.1"
	case v.Major == 6 && v.Minor == 2:
		return "Windows 8"
	case v.Major == 6 && v.Minor == 1:
		return "Windows 7"
	case v.Major == 6 && v.Minor == 0:
		return "Windows Vista"
	case v.Major == 5 && v.Minor == 1:
		return "Windows XP"
	case v.Major == 5 && v.Minor == 0:
		return "Windows 2000"
	}
	return fmt.Sprintf("Windows %d.%d (build %d)", v.Major, v.Minor, v.Build)
}

// serverName returns the name of a Windows Server version.
func serverName(v Version) string {
	switch {
	case v.Major == 10 && v.Build >= 26100:
		return "Windows Server 2025"
	case v.Major == 10 && v.Build >= 20348:
		return "Windows Server 2022"
	case v.Major == 10 && v.Build >= 17763:
		return "Windows Server 2019"
	// Windows Server 2016 is build 14393. The releases between it and
	// Windows Server 2019, 1709 and 1803 for example, carry no name of
	// their own here.
	case v.Major == 10 && v.Build >= 14393 && v.Build < 15063:
		return "Windows Server 2016"
	case v.Major == 6 && v.Minor == 3:
		return "Windows Server 2012 R2"
	case v.Major == 6 && v.Minor == 2:
		return "Windows Server 2012"
	case v.Major == 6 && v.Minor == 1:
		return "Windows Server 2008 R2"
	case v.Major == 6 && v.Minor == 0:
		return "Windows Server 2008"
	case v.Major == 5 && v.Minor == 2:
		return "Windows Server 2003"
	}
	return fmt.Sprintf("Windows Server %d.%d (build %d)", v.Major, v.Minor, v.Build)
}

// AtLeast reports whether v is the given version or a later one.
func (v Version) AtLeast(major, minor, build uint32) bool {
	if v.Major != major {
		return v.Major > major
	}
	if v.Minor != minor {
		return v.Minor > minor
	}
	return v.Build >= build
}
