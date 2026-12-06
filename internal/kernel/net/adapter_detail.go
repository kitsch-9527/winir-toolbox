package net

import (
	"fmt"
	"net"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// AdapterDetail 网卡完整配置详情（ipconfig /all 级）。
type AdapterDetail struct {
	Name         string `desc:"适配器名" json:"name"`
	Description  string `desc:"硬件描述" json:"description"`
	PhysicalAddr string `desc:"MAC 地址" json:"physical_addr"`

	IsPhysical  bool   `desc:"是否实体网卡" json:"is_physical"`
	PnPDeviceId string `desc:"PnP 设备 ID" json:"pnp_device_id"`
	LinkStatus  bool   `desc:"硬件链接状态" json:"link_status"`
	IpEnabled   bool   `desc:"TCP/IP 是否绑定" json:"ip_enabled"`

	IpAddr         string `desc:"IPv4 地址" json:"ip_addr"`
	SubnetMask     string `desc:"子网掩码" json:"subnet_mask"`
	DefaultGateway string `desc:"默认网关" json:"default_gateway"`

	DhcpEnabled   bool   `desc:"是否启用 DHCP" json:"dhcp_enabled"`
	DhcpServer    string `desc:"DHCP 服务器地址" json:"dhcp_server"`
	LeaseObtained string `desc:"租约获取时间" json:"lease_obtained"`
	LeaseExpires  string `desc:"租约过期时间" json:"lease_expires"`

	DnsServers []string `desc:"DNS 服务器列表" json:"dns_servers"`
	DnsSuffix  string   `desc:"连接特定的 DNS 后缀" json:"dns_suffix"`

	Speed          string `desc:"连接速度" json:"speed"`
	NetbiosEnabled string `desc:"NetBIOS 状态" json:"netbios_enabled"`
	Mtu            uint32 `desc:"MTU 大小" json:"mtu"`
}

// IP helper API flags
const (
	ipAdapterDhcpEnabled             = 0x04
	ipAdapterNetbiosOverTcpipEnabled = 0x40
	ipAdapterIpv4Enabled             = 0x80
	ipAdapterIpv6Enabled             = 0x100
)

// Interface types used for IsPhysical heuristic
const (
	ifTypeEthernetCsmacd   = 6
	ifTypeIeee80211        = 71
	ifTypeSoftwareLoopback = 24
)

// Network adapter setup class GUID for PnP device ID registry lookup
var netAdapterClassGUID = "{4d36e972-e325-11ce-bfc1-08002be10318}"

// getAdapterGUID extracts the adapter GUID string from IpAdapterAddresses.
// AdapterName is a PCHAR (ANSI adapter GUID), not UTF-16; interpreting it as
// UTF-16 produced garbage, so every registry lookup keyed on the GUID missed.
func getAdapterGUID(p *windows.IpAdapterAddresses) string {
	if p.AdapterName == nil {
		return ""
	}
	return windows.BytePtrToString(p.AdapterName)
}

// readMtuFromRegistry reads the MTU from the registry for a given adapter GUID.
// The value is stored at:
//
//	HKLM\SYSTEM\CurrentControlSet\Services\Tcpip\Parameters\Interfaces\{GUID}\MTU
func readMtuFromRegistry(guid string) uint32 {
	if guid == "" {
		return 0
	}
	tcpipKey := `SYSTEM\CurrentControlSet\Services\Tcpip\Parameters\Interfaces\` + guid
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, tcpipKey, registry.QUERY_VALUE)
	if err != nil {
		return 0
	}
	defer k.Close()

	val, _, err := k.GetIntegerValue("MTU")
	if err != nil {
		return 0
	}
	// 0xFFFFFFFF means "automatic" — treat as 0 to let caller decide
	if uint32(val) == 0xFFFFFFFF {
		return 0
	}
	return uint32(val)
}

// readPnPDeviceId reads the PnP device ID from the registry for a given
// adapter GUID. The value is stored at:
//
//	HKLM\SYSTEM\CurrentControlSet\Control\Network\{ClassGUID}\{IfGUID}\Connection\PnpInstanceID
func readPnPDeviceId(guid string) string {
	if guid == "" {
		return ""
	}
	connKey := fmt.Sprintf(
		`SYSTEM\CurrentControlSet\Control\Network\%s\%s\Connection`,
		netAdapterClassGUID, guid,
	)
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, connKey, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()

	s, _, err := k.GetStringValue("PnpInstanceID")
	if err != nil {
		return ""
	}
	return s
}

// readDhcpLeaseTime reads a DHCP lease time from the registry as a formatted
// string. The values are stored as FILETIME (8-byte binary) under:
//
//	HKLM\SYSTEM\CurrentControlSet\Services\Tcpip\Parameters\Interfaces\{GUID}
func readDhcpLeaseTime(guid, valueName string) string {
	if guid == "" {
		return ""
	}
	tcpipKey := `SYSTEM\CurrentControlSet\Services\Tcpip\Parameters\Interfaces\` + guid
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, tcpipKey, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()

	// Try FILETIME format first (REG_BINARY, 8 bytes)
	val, valType, err := k.GetBinaryValue(valueName)
	if err == nil && len(val) >= 8 && valType == registry.BINARY {
		ft := &syscall.Filetime{
			LowDateTime:  uint32(val[0]) | uint32(val[1])<<8 | uint32(val[2])<<16 | uint32(val[3])<<24,
			HighDateTime: uint32(val[4]) | uint32(val[5])<<8 | uint32(val[6])<<16 | uint32(val[7])<<24,
		}
		nanos := ft.Nanoseconds()
		if nanos != 0 {
			return time.Unix(0, nanos).Format(time.RFC3339)
		}
	}

	// Fallback: try DWORD format (Unix timestamp)
	dw, _, err := k.GetIntegerValue(valueName)
	if err == nil && dw > 0 {
		return time.Unix(int64(dw), 0).Format(time.RFC3339)
	}

	return ""
}

// readNetbiosSetting reads the NetBIOS setting for an adapter.
// The value is stored at:
//
//	HKLM\SYSTEM\CurrentControlSet\Services\NetBT\Parameters\Interfaces\Tcpip_{GUID}\NetbiosOptions
func readNetbiosSetting(guid string) string {
	if guid == "" {
		return ""
	}
	netbtKey := `SYSTEM\CurrentControlSet\Services\NetBT\Parameters\Interfaces\Tcpip_` + guid
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, netbtKey, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()

	val, _, err := k.GetIntegerValue("NetbiosOptions")
	if err != nil {
		// Key exists but value missing — default
		return ""
	}
	switch uint32(val) {
	case 0:
		return "Default"
	case 1:
		return "Enabled"
	case 2:
		return "Disabled"
	default:
		return fmt.Sprintf("Unknown(%d)", val)
	}
}

// isPhysicalIfType returns true if the interface type corresponds to a physical
// network adapter (as opposed to tunnel, loopback, virtual, etc.).
func isPhysicalIfType(ifType uint32) bool {
	switch ifType {
	case ifTypeEthernetCsmacd, ifTypeIeee80211:
		return true
	default:
		return false
	}
}

// ip4PrefixLenToMask converts an IPv4 prefix length (e.g. 24) to a dotted
// subnet mask string (e.g. "255.255.255.0").
func ip4PrefixLenToMask(prefixLen uint8) string {
	if prefixLen > 32 {
		return ""
	}
	mask := net.CIDRMask(int(prefixLen), 32)
	return fmt.Sprintf("%d.%d.%d.%d", mask[0], mask[1], mask[2], mask[3])
}

// formatSpeed formats a link speed in bps to a human-readable string.
func formatSpeed(speed uint64) string {
	if speed == 0 {
		return ""
	}
	// speed is in bps
	units := []string{"bps", "Kbps", "Mbps", "Gbps"}
	val := float64(speed)
	unitIdx := 0
	for val >= 1000 && unitIdx < len(units)-1 {
		val /= 1000
		unitIdx++
	}
	if unitIdx >= 2 {
		return fmt.Sprintf("%.0f %s", val, units[unitIdx])
	}
	return fmt.Sprintf("%.0f %s", val, units[unitIdx])
}

// parseAdapterDetail converts a windows.IpAdapterAddresses struct into an
// AdapterDetail, reading additional data from the registry.
func parseAdapterDetail(p *windows.IpAdapterAddresses) AdapterDetail {
	guid := getAdapterGUID(p)

	d := AdapterDetail{
		Name:           windows.UTF16PtrToString(p.FriendlyName),
		Description:    windows.UTF16PtrToString(p.Description),
		LinkStatus:     p.OperStatus == windows.IfOperStatusUp,
		IsPhysical:     isPhysicalIfType(p.IfType),
		Speed:          formatSpeed(p.TransmitLinkSpeed),
		Mtu:            readMtuFromRegistry(guid),
		PnPDeviceId:    readPnPDeviceId(guid),
		DhcpEnabled:    (p.Flags & ipAdapterDhcpEnabled) != 0,
		NetbiosEnabled: readNetbiosSetting(guid),
		IpEnabled:      (p.Flags & ipAdapterIpv4Enabled) != 0,
		DnsSuffix:      windows.UTF16PtrToString(p.DnsSuffix),
	}

	// If MTU is 0 from registry, fall back to API value
	if d.Mtu == 0 && p.Mtu > 0 {
		d.Mtu = p.Mtu
	}

	// Physical address (MAC)
	if p.PhysicalAddressLength > 0 {
		parts := make([]string, p.PhysicalAddressLength)
		for i := uint32(0); i < p.PhysicalAddressLength; i++ {
			parts[i] = fmt.Sprintf("%02x", p.PhysicalAddress[i])
		}
		d.PhysicalAddr = strings.Join(parts, "-")
	}

	// IPv4 address from FirstUnicastAddress
	for addr := p.FirstUnicastAddress; addr != nil; addr = addr.Next {
		if addr.Address.Sockaddr == nil {
			continue
		}
		family := *(*uint16)(unsafe.Pointer(addr.Address.Sockaddr))
		if family == windows.AF_INET {
			sa4 := (*windows.RawSockaddrInet4)(unsafe.Pointer(addr.Address.Sockaddr))
			d.IpAddr = net.IP(sa4.Addr[:]).String()
			d.SubnetMask = ip4PrefixLenToMask(addr.OnLinkPrefixLength)
			break // take first IPv4 address
		}
	}

	// Default gateway
	for gw := p.FirstGatewayAddress; gw != nil; gw = gw.Next {
		if gw.Address.Sockaddr == nil {
			continue
		}
		family := *(*uint16)(unsafe.Pointer(gw.Address.Sockaddr))
		if family == windows.AF_INET {
			sa4 := (*windows.RawSockaddrInet4)(unsafe.Pointer(gw.Address.Sockaddr))
			d.DefaultGateway = net.IP(sa4.Addr[:]).String()
			break
		}
	}

	// DHCP server
	dhcpIP := p.Dhcpv4Server.IP()
	if dhcpIP != nil {
		d.DhcpServer = dhcpIP.String()
	}

	// DNS servers
	for dns := p.FirstDnsServerAddress; dns != nil; dns = dns.Next {
		if dns.Address.Sockaddr == nil {
			continue
		}
		family := *(*uint16)(unsafe.Pointer(dns.Address.Sockaddr))
		var ipStr string
		if family == windows.AF_INET {
			sa4 := (*windows.RawSockaddrInet4)(unsafe.Pointer(dns.Address.Sockaddr))
			ipStr = net.IP(sa4.Addr[:]).String()
		} else if family == windows.AF_INET6 {
			sa6 := (*windows.RawSockaddrInet6)(unsafe.Pointer(dns.Address.Sockaddr))
			ipStr = net.IP(sa6.Addr[:]).String()
		} else {
			continue
		}
		d.DnsServers = append(d.DnsServers, ipStr)
	}

	// DHCP lease times
	d.LeaseObtained = readDhcpLeaseTime(guid, "DhcpLeaseObtainedTime")
	d.LeaseExpires = readDhcpLeaseTime(guid, "DhcpLeaseExpiresTime")

	return d
}

// GetAllAdapterDetails 枚举所有网络适配器的完整配置详情。
func GetAllAdapterDetails() ([]AdapterDetail, error) {
	flags := uint32(windows.GAA_FLAG_INCLUDE_PREFIX | windows.GAA_FLAG_INCLUDE_GATEWAYS)

	// Determine required buffer size
	var bufSize uint32
	err := windows.GetAdaptersAddresses(windows.AF_UNSPEC, flags, 0, nil, &bufSize)
	if err != nil && err != windows.ERROR_BUFFER_OVERFLOW {
		// Some systems return a valid size even on success (when buffer is nil)
		// If no error and bufSize is 0, use a default
		if err != windows.ERROR_INSUFFICIENT_BUFFER && bufSize == 0 {
			bufSize = 16384
		}
	}

	// Allocate buffer
	if bufSize == 0 {
		bufSize = 16384
	}

	// Retry loop in case buffer is too small
	const maxBufSize = 256 * 1024
	var buf []byte
	for {
		buf = make([]byte, bufSize)
		p := (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0]))
		err = windows.GetAdaptersAddresses(windows.AF_UNSPEC, flags, 0, p, &bufSize)
		if err == nil {
			break
		}
		if err == windows.ERROR_BUFFER_OVERFLOW || err == windows.ERROR_INSUFFICIENT_BUFFER {
			if bufSize > maxBufSize {
				return nil, fmt.Errorf("GetAdaptersAddresses: buffer too large (%d)", bufSize)
			}
			if len(buf) >= int(bufSize) {
				return nil, fmt.Errorf("GetAdaptersAddresses: insufficient buffer even after retry")
			}
			continue
		}
		return nil, fmt.Errorf("GetAdaptersAddresses: %w", err)
	}

	if len(buf) == 0 {
		return nil, fmt.Errorf("GetAdaptersAddresses: empty buffer")
	}

	var details []AdapterDetail
	p := (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0]))
	for p != nil {
		d := parseAdapterDetail(p)
		details = append(details, d)
		p = p.Next
	}
	return details, nil
}

// GetAdapterDetail 按适配器名（FriendlyName）查询网卡完整配置详情。
// 如果未找到对应适配器，返回 nil, nil。
func GetAdapterDetail(name string) (*AdapterDetail, error) {
	if name == "" {
		return nil, fmt.Errorf("adapter name must not be empty")
	}

	all, err := GetAllAdapterDetails()
	if err != nil {
		return nil, err
	}

	for _, d := range all {
		// Case-insensitive comparison
		if strings.EqualFold(d.Name, name) {
			return &d, nil
		}
	}
	return nil, nil
}
