//go:build windows

//lint:file-ignore ST1003 the names of the Windows API keep their spelling

// Package network reads the endpoints, the interfaces and the neighbour
// tables of the network of Windows, and the filters of its filter platform.
package network

import (
	"encoding/binary"
	"fmt"
	"net"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
)

// MIB_TCPROW_OWNER_PID is a TCP connection of IPv4 and the process that holds it.
type MIB_TCPROW_OWNER_PID struct {
	DwState      uint32
	DwLocalAddr  uint32
	DwLocalPort  uint32
	DwRemoteAddr uint32
	DwRemotePort uint32
	DwOwningPid  uint32
}

// MIB_TCP6ROW_OWNER_PID is a TCP connection of IPv6 and the process that holds it.
type MIB_TCP6ROW_OWNER_PID struct {
	LocalAddr     [16]byte
	LocalScopeID  uint32
	LocalPort     uint32
	RemoteAddr    [16]byte
	RemoteScopeID uint32
	RemotePort    uint32
	DwState       uint32
	DwOwningPid   uint32
}

// MIB_UDPROW_OWNER_PID is a UDP endpoint of IPv4 and the process that holds it.
type MIB_UDPROW_OWNER_PID struct {
	DwLocalAddr uint32
	DwLocalPort uint32
	DwOwningPid uint32
}

// MIB_UDP6ROW_OWNER_PID is a UDP endpoint of IPv6 and the process that holds it.
type MIB_UDP6ROW_OWNER_PID struct {
	LocalAddr    [16]byte
	LocalScopeID uint32
	LocalPort    uint32
	DwOwningPid  uint32
}

// InterfaceInfo describes an interface of the network.
type InterfaceInfo struct {
	Name        string
	Description string
	IP          string
	MAC         []byte
	IsUp        bool
	Speed       uint64
}

// ARPEntry is an entry of the table that maps addresses of IPv6 and IPv4.
type ARPEntry struct {
	IP      string
	MAC     []byte
	IfIndex uint32
}

// RouteEntry is an entry of the routing table.
type RouteEntry struct {
	Destination net.IPNet
	NextHop     net.IP
	IfIndex     uint32
	Metric      uint32
}

const (
	AF_INET                 = 2
	AF_INET6                = 23
	TCP_TABLE_OWNER_PID_ALL = 5
	UDP_TABLE_OWNER_PID     = 1
)

// MibTCPState is the state of a TCP connection.
const (
	MibTCPStateClosed = iota + 1
	MibTCPStateListen
	MibTCPStateSynSent
	MibTCPStateSynRcvd
	MibTCPStateEstablished
	MibTCPStateFinWait1
	MibTCPStateFinWait2
	MibTCPStateCloseWait
	MibTCPStateClosing
	MibTCPStateLastAck
	MibTCPStateTimeWait
	MibTCPStateDeleteTCB
)

// TCPState returns the name of the state of a TCP connection.
func TCPState(state uint32) string {
	switch state {
	case MibTCPStateClosed:
		return "CLOSED"
	case MibTCPStateListen:
		return "LISTENING"
	case MibTCPStateSynSent:
		return "SYN_SENT"
	case MibTCPStateSynRcvd:
		return "SYN_RCVD"
	case MibTCPStateEstablished:
		return "ESTABLISHED"
	case MibTCPStateFinWait1:
		return "FIN_WAIT1"
	case MibTCPStateFinWait2:
		return "FIN_WAIT2"
	case MibTCPStateCloseWait:
		return "CLOSE_WAIT"
	case MibTCPStateClosing:
		return "CLOSING"
	case MibTCPStateLastAck:
		return "LAST_ACK"
	case MibTCPStateTimeWait:
		return "TIME_WAIT"
	case MibTCPStateDeleteTCB:
		return "DELETE_TCB"
	default:
		return fmt.Sprintf("UNKNOWN(%d)", state)
	}
}

// InetNtoa returns the dotted form of an IPv4 address in network byte order.
func InetNtoa(addr uint32) string {
	return net.IPv4(
		byte(addr>>24),
		byte(addr>>16),
		byte(addr>>8),
		byte(addr),
	).String()
}

// InetNtoa6 returns the text form of an IPv6 address in network byte order.
func InetNtoa6(addr [16]byte) string {
	return net.IP(addr[:]).String()
}

// Ntohs returns a port in host byte order from network byte order.
func Ntohs(port uint32) uint16 {
	return uint16((port>>8)|(port<<8)) & 0xffff
}

// CalloutInfo describes a callout of the filter platform.
type CalloutInfo struct {
	CalloutID   uint32
	CalloutKey  windows.GUID
	Name        string
	Description string
}

// FwpmCallout holds a callout with its display data and its provider.
type FwpmCallout struct {
	CalloutKey   windows.GUID
	Name         string
	Description  string
	Flags        FwpmFilterFlags
	ProviderKey  *windows.GUID
	ProviderData FwpByteBlob
	LayerKey     LayerID
	CalloutID    uint32
}

// FwpmFilter holds a filter with its conditions and its action.
type FwpmFilter struct {
	FilterKey           windows.GUID
	Name                string
	Description         string
	Flags               FwpmFilterFlags
	ProviderKey         *windows.GUID
	ProviderData        FwpByteBlob
	LayerKey            LayerID
	SublayerKey         SublayerID
	Weight              FwpValue0
	NumFilterConditions uint32
	FilterConditions    *FwpmFilterCondition0
	Action              FwpmAction0
	RawContext          uint64
	ProviderContextKey  windows.GUID
	Reserved            *windows.GUID
	FilterID            uint64
	EffectiveWeight     FwpValue0
}

func readRows[T any](buffer []byte, numEntries uint32) ([]T, error) {
	if numEntries == 0 {
		return nil, nil
	}
	var row T
	rowSize := unsafe.Sizeof(row)
	headerSize := uintptr(4)
	totalSize := headerSize + rowSize*uintptr(numEntries)
	if uintptr(len(buffer)) < totalSize {
		return nil, fmt.Errorf("buffer too small: need %d, have %d", totalSize, len(buffer))
	}
	rows := make([]T, numEntries)
	for i := uint32(0); i < numEntries; i++ {
		offset := headerSize + rowSize*uintptr(i)
		rows[i] = *(*T)(unsafe.Pointer(&buffer[offset]))
	}
	return rows, nil
}

// TCP4Endpoints returns the TCP connections of IPv4.
func TCP4Endpoints() ([]MIB_TCPROW_OWNER_PID, error) {
	return tcpEndpoints(MIB_TCPROW_OWNER_PID{}, AF_INET, TCP_TABLE_OWNER_PID_ALL)
}

// TCP6Endpoints returns the TCP connections of IPv6.
func TCP6Endpoints() ([]MIB_TCP6ROW_OWNER_PID, error) {
	return tcpEndpoints(MIB_TCP6ROW_OWNER_PID{}, AF_INET6, TCP_TABLE_OWNER_PID_ALL)
}

func tcpEndpoints[T any](_ T, af, tableClass int) ([]T, error) {
	buf, err := winapi.BufferQuery(winapi.FuncStrategy(func(buf []byte) (int, error) {
		var size uint32 = uint32(len(buf))
		p := (*byte)(nil)
		if len(buf) > 0 {
			p = &buf[0]
		}
		if code := winapi.GetExtendedTcpTable(unsafe.Pointer(p), &size, 0, uint32(af), uint32(tableClass), 0); code != 0 {
			err := syscall.Errno(code)
			if winapi.IsErrInsufficientBuffer(err) {
				return 0, &winapi.ErrInsufficientBuffer{Size: int(size)}
			}
			return 0, err
		}
		return int(size), nil
	}))
	if err != nil {
		return nil, fmt.Errorf("tcp: %w", err)
	}
	if len(buf) < 4 {
		return nil, fmt.Errorf("tcp: buffer too small for header")
	}
	return readRows[T](buf, binary.LittleEndian.Uint32(buf[:4]))
}

// UDP4Endpoints returns the UDP endpoints of IPv4.
func UDP4Endpoints() ([]MIB_UDPROW_OWNER_PID, error) {
	return udpEndpoints(MIB_UDPROW_OWNER_PID{}, AF_INET, UDP_TABLE_OWNER_PID)
}

// UDP6Endpoints returns the UDP endpoints of IPv6.
func UDP6Endpoints() ([]MIB_UDP6ROW_OWNER_PID, error) {
	return udpEndpoints(MIB_UDP6ROW_OWNER_PID{}, AF_INET6, UDP_TABLE_OWNER_PID)
}

func udpEndpoints[T any](_ T, af, tableClass int) ([]T, error) {
	buf, err := winapi.BufferQuery(winapi.FuncStrategy(func(buf []byte) (int, error) {
		var size uint32 = uint32(len(buf))
		p := (*byte)(nil)
		if len(buf) > 0 {
			p = &buf[0]
		}
		if code := winapi.GetExtendedUdpTable(unsafe.Pointer(p), &size, 0, uint32(af), uint32(tableClass), 0); code != 0 {
			err := syscall.Errno(code)
			if winapi.IsErrInsufficientBuffer(err) {
				return 0, &winapi.ErrInsufficientBuffer{Size: int(size)}
			}
			return 0, err
		}
		return int(size), nil
	}))
	if err != nil {
		return nil, fmt.Errorf("udp: %w", err)
	}
	if len(buf) < 4 {
		return nil, fmt.Errorf("udp: buffer too small for header")
	}
	return readRows[T](buf, binary.LittleEndian.Uint32(buf[:4]))
}

// WfpCallouts returns the callouts of the filter engine. It uses the session
// that the caller passes, or a session of its own.
func WfpCallouts(session ...*WfpSession) ([]FwpmCallout, error) {
	if len(session) > 0 {
		return session[0].Callouts()
	}
	s, err := NewWfpSession()
	if err != nil {
		return nil, err
	}
	defer s.Close()
	return s.Callouts()
}

// WfpFilters returns the filters of the filter engine. It uses the session
// that the caller passes, or a session of its own.
func WfpFilters(session ...*WfpSession) ([]FwpmFilter, error) {
	if len(session) > 0 {
		return session[0].Filters()
	}
	s, err := NewWfpSession()
	if err != nil {
		return nil, err
	}
	defer s.Close()
	return s.Filters()
}

// Interfaces returns the interfaces of the network.
func Interfaces() ([]InterfaceInfo, error) {
	buf, err := winapi.BufferQuery(winapi.FuncStrategy(func(buf []byte) (int, error) {
		var bufSize uint32 = uint32(len(buf))
		p := (*byte)(nil)
		if len(buf) > 0 {
			p = &buf[0]
		}
		err := windows.GetAdaptersAddresses(
			windows.AF_UNSPEC,
			0x0010, // GAA_FLAG_INCLUDE_PREFIX
			0,
			(*windows.IpAdapterAddresses)(unsafe.Pointer(p)),
			&bufSize,
		)
		if err != nil {
			if err == windows.ERROR_BUFFER_OVERFLOW || winapi.IsErrInsufficientBuffer(err) {
				return int(bufSize), &winapi.ErrInsufficientBuffer{Size: int(bufSize)}
			}
			return 0, err
		}
		return int(bufSize), nil
	}))
	if err != nil {
		return nil, fmt.Errorf("GetAdaptersAddresses: %w", err)
	}
	if len(buf) == 0 {
		return nil, fmt.Errorf("GetAdaptersAddresses returned empty buffer")
	}

	var ifaces []InterfaceInfo
	p := (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0]))
	for p != nil {
		info := InterfaceInfo{
			Name:  windows.UTF16PtrToString(p.FriendlyName),
			IsUp:  p.OperStatus == 1,
			Speed: p.TransmitLinkSpeed,
		}
		if p.Description != nil {
			info.Description = windows.UTF16PtrToString(p.Description)
		}
		if p.FirstUnicastAddress != nil {
			sa := p.FirstUnicastAddress.Address.Sockaddr
			if sa != nil {
				family := *(*uint16)(unsafe.Pointer(sa))
				if family == windows.AF_INET {
					sa4 := (*windows.RawSockaddrInet4)(unsafe.Pointer(sa))
					info.IP = net.IP(sa4.Addr[:]).String()
				} else if family == windows.AF_INET6 {
					sa6 := (*windows.RawSockaddrInet6)(unsafe.Pointer(sa))
					info.IP = net.IP(sa6.Addr[:]).String()
				}
			}
		}
		if p.PhysicalAddressLength > 0 {
			info.MAC = make([]byte, p.PhysicalAddressLength)
			copy(info.MAC, p.PhysicalAddress[:p.PhysicalAddressLength])
		}
		ifaces = append(ifaces, info)
		p = p.Next
	}
	return ifaces, nil
}

// ARP returns the entries of the table that maps addresses to hardware.
func ARP() ([]ARPEntry, error) {
	var table unsafe.Pointer
	err := winapi.GetIPNetTable2(windows.AF_UNSPEC, &table)
	if err != nil {
		return nil, fmt.Errorf("GetIPNetTable2: %w", err)
	}
	defer winapi.FreeMibTable(table)

	type mibIpNetRow2 struct {
		Address            [28]byte
		InterfaceIndex     uint32
		InterfaceLUID      uint64
		PhysicalAddress    [32]byte
		PhysicalAddressLen uint32
		State              uint32
		_                  [8]byte
	}

	numEntries := *(*uint32)(table)
	rowSize := unsafe.Sizeof(mibIpNetRow2{})
	firstRow := unsafe.Pointer(uintptr(table) + 8)

	entries := make([]ARPEntry, 0, numEntries)
	for i := uint32(0); i < numEntries; i++ {
		r := *(*mibIpNetRow2)(unsafe.Pointer(uintptr(firstRow) + rowSize*uintptr(i)))

		macLen := r.PhysicalAddressLen
		if macLen > 32 {
			macLen = 32
		}
		mac := make([]byte, macLen)
		copy(mac, r.PhysicalAddress[:macLen])

		var ip string
		family := *(*uint16)(unsafe.Pointer(&r.Address[0]))
		if family == windows.AF_INET {
			ip = net.IP(r.Address[4:8]).String()
		} else if family == windows.AF_INET6 {
			ip = net.IP(r.Address[8:24]).String()
		}

		entries = append(entries, ARPEntry{
			IP:      ip,
			MAC:     mac,
			IfIndex: r.InterfaceIndex,
		})
	}
	return entries, nil
}

// Route returns the entries of the routing table.
func Route() ([]RouteEntry, error) {
	var table unsafe.Pointer
	err := winapi.GetIPForwardTable2(windows.AF_UNSPEC, &table)
	if err != nil {
		return nil, fmt.Errorf("GetIPForwardTable2: %w", err)
	}
	defer winapi.FreeMibTable(table)

	type mibIpForwardRow2 struct {
		InterfaceLUID     uint64
		InterfaceIndex    uint32
		DestinationPrefix [32]byte
		NextHop           [28]byte
		SitePrefixLength  uint8
		_                 [3]byte
		ValidLifetime     uint32
		PreferredLifetime uint32
		Metric            uint32
		_                 [16]byte
	}

	numEntries := *(*uint32)(table)
	rowSize := unsafe.Sizeof(mibIpForwardRow2{})
	firstRow := unsafe.Pointer(uintptr(table) + 8)

	entries := make([]RouteEntry, 0, numEntries)
	for i := uint32(0); i < numEntries; i++ {
		r := *(*mibIpForwardRow2)(unsafe.Pointer(uintptr(firstRow) + rowSize*uintptr(i)))

		destFamily := *(*uint16)(unsafe.Pointer(&r.DestinationPrefix[0]))
		var dest net.IPNet
		if destFamily == windows.AF_INET {
			dest.IP = net.IP(r.DestinationPrefix[4:8])
			dest.Mask = net.CIDRMask(int(r.DestinationPrefix[28]), 32)
		} else if destFamily == windows.AF_INET6 {
			dest.IP = net.IP(r.DestinationPrefix[8:24])
			dest.Mask = net.CIDRMask(int(r.DestinationPrefix[28]), 128)
		}

		nextHopFamily := *(*uint16)(unsafe.Pointer(&r.NextHop[0]))
		var nextHop net.IP
		if nextHopFamily == windows.AF_INET {
			nextHop = net.IP(r.NextHop[4:8])
		} else if nextHopFamily == windows.AF_INET6 {
			nextHop = net.IP(r.NextHop[8:24])
		}

		entries = append(entries, RouteEntry{
			Destination: dest,
			NextHop:     nextHop,
			IfIndex:     r.InterfaceIndex,
			Metric:      r.Metric,
		})
	}
	return entries, nil
}
