package net

import (
	"errors"
	"fmt"

	netapi "github.com/kitsch-9527/wcorefx/network"
	ps "github.com/kitsch-9527/wcorefx/process"
	windows "golang.org/x/sys/windows"
)

// InterfaceInfo 包装 wcorefx/netapi.InterfaceInfo，MAC 转为可读字符串
type InterfaceInfo struct {
	Name        string
	Description string
	IP          string
	MAC         string
	IsUp        bool
	Speed       uint64
}

// RouteEntry 包装路由表条目
type RouteEntry struct {
	Destination string
	NextHop     string
	Metric      uint32
}

// NetWorkEndpointItem 存储网络端点信息，包含IP版本、协议、地址端口等详细信息
type NetWorkEndpointItem struct {
	Protocol      string // 协议名称，如"TCP"
	Local         string // 本地地址:端口字符串
	Remote        string // 远程地址:端口字符串
	ReadableState string // 可读的状态字符串
	Pid           uint32 // 所属进程ID
	ProcPath      string // 进程信息路径

}

// getProcPath 获取指定进程的路径信息 内部使用
func getProcPath(pid uint32) (path string) {
	p, err := ps.Open(pid)
	if err != nil {
		return "-"
	}
	defer p.Close()
	path, err = p.Path()
	if err != nil {
		return "-"
	}
	return
}

// enumTcp4Endpoints 枚举系统中所有IPv4的TCP端点信息
func enumTcp4Endpoints() (endpoints []NetWorkEndpointItem, err error) {
	rows, err := netapi.TCP4Endpoints()
	if err != nil {
		return endpoints, fmt.Errorf("获取IPv4 TCP端点信息失败: %w", err)
	}
	for _, row := range rows {
		endpoints = append(endpoints, NetWorkEndpointItem{
			Protocol:      "TCP4",
			Pid:           row.DwOwningPid,
			ProcPath:      getProcPath(row.DwOwningPid),
			ReadableState: netapi.TCPState(row.DwState),
			Local:         fmt.Sprintf("%s:%d", netapi.InetNtoa(row.DwLocalAddr), netapi.Ntohs(row.DwLocalPort)),
			Remote:        fmt.Sprintf("%s:%d", netapi.InetNtoa(row.DwRemoteAddr), netapi.Ntohs(row.DwRemotePort)),
		})
	}
	return endpoints, nil
}

// enumTcp6Endpoints 枚举系统中所有IPv6的TCP端点信息
func enumTcp6Endpoints() (endpoints []NetWorkEndpointItem, err error) {
	rows, err := netapi.TCP6Endpoints()
	if err != nil {
		return endpoints, fmt.Errorf("获取IPv6 TCP端点信息失败: %w", err)
	}
	for _, row := range rows {
		endpoints = append(endpoints, NetWorkEndpointItem{
			Protocol:      "TCP6",
			Pid:           row.DwOwningPid,
			ProcPath:      getProcPath(row.DwOwningPid),
			ReadableState: netapi.TCPState(row.DwState),
			Local:         fmt.Sprintf("[%s]:%d", netapi.InetNtoa6(row.LocalAddr), netapi.Ntohs(row.LocalPort)),
			Remote:        fmt.Sprintf("[%s]:%d", netapi.InetNtoa6(row.RemoteAddr), netapi.Ntohs(row.RemotePort)),
		})
	}
	return endpoints, nil
}

// enumUdp4Endpoints 枚举系统中所有IPv4的UDP端点信息
func enumUdp4Endpoints() (endpoints []NetWorkEndpointItem, err error) {
	rows, err := netapi.UDP4Endpoints()
	if err != nil {
		return endpoints, fmt.Errorf("获取IPv4 UDP端点信息失败: %w", err)
	}
	for _, row := range rows {
		endpoints = append(endpoints, NetWorkEndpointItem{
			Protocol:      "UDP4",
			Pid:           row.DwOwningPid,
			ProcPath:      getProcPath(row.DwOwningPid),
			ReadableState: "",
			Local:         fmt.Sprintf("%s:%d", netapi.InetNtoa(row.DwLocalAddr), netapi.Ntohs(row.DwLocalPort)),
			Remote:        "*:*",
		})
	}
	return endpoints, nil
}

// enumUdp6Endpoints 枚举系统中所有IPv6的UDP端点信息
func enumUdp6Endpoints() (endpoints []NetWorkEndpointItem, err error) {
	rows, err := netapi.UDP6Endpoints()
	if err != nil {
		return endpoints, fmt.Errorf("获取IPv6 UDP端点信息失败: %w", err)
	}
	for _, row := range rows {
		endpoints = append(endpoints, NetWorkEndpointItem{
			Protocol:      "UDP6",
			Pid:           row.DwOwningPid,
			ProcPath:      getProcPath(row.DwOwningPid),
			ReadableState: "",
			Local:         fmt.Sprintf("[%s]:%d", netapi.InetNtoa6(row.LocalAddr), netapi.Ntohs(row.LocalPort)),
			Remote:        "*:*",
		})
	}
	return endpoints, nil
}

type WfpFilters struct {
	FilterKey   string
	CalloutId   string
	CalloutKey  string
	Name        string
	Description string
}

func EnumWfpFilters() ([]WfpFilters, error) {
	var calloutMap = make(map[windows.GUID]netapi.FwpmCallout)
	var wfpFilters []WfpFilters
	callouts, err := netapi.WfpCallouts()
	if err != nil {
		return nil, err
	}
	for _, callout := range callouts {
		calloutMap[callout.CalloutKey] = callout
	}
	filters, err := netapi.WfpFilters()
	if err != nil {
		return nil, err
	}
	for _, filter := range filters {
		calloutKey := filter.Action.GUID
		if callout, ok := calloutMap[calloutKey]; ok {
			wfpFilters = append(wfpFilters, WfpFilters{
				FilterKey:   filter.FilterKey.String(),
				CalloutId:   fmt.Sprintf("0x%x", callout.CalloutID),
				CalloutKey:  callout.CalloutKey.String(),
				Name:        callout.Name,
				Description: callout.Description,
			})
		}
	}

	return wfpFilters, nil
}

// GetEndpoints 获取指定协议和IP版本的端点信息。
func GetEndpoints(protocol, ipVersion string) ([]NetWorkEndpointItem, error) {
	switch protocol {
	case "tcp":
		switch ipVersion {
		case "4":
			return enumTcp4Endpoints()
		case "6":
			return enumTcp6Endpoints()
		default:
			v4, err4 := enumTcp4Endpoints()
			v6, err6 := enumTcp6Endpoints()
			return append(v4, v6...), errors.Join(err4, err6)
		}
	case "udp":
		switch ipVersion {
		case "4":
			return enumUdp4Endpoints()
		case "6":
			return enumUdp6Endpoints()
		default:
			v4, err4 := enumUdp4Endpoints()
			v6, err6 := enumUdp6Endpoints()
			return append(v4, v6...), errors.Join(err4, err6)
		}
	default:
		return nil, fmt.Errorf("未知协议: %s", protocol)
	}
}

// ProcInfo 获取指定进程ID的网络信息。pid为-1表示所有进程。
func ProcInfo(pid int32) ([]NetWorkEndpointItem, error) {
	var netPont []NetWorkEndpointItem
	tcp4, err4 := enumTcp4Endpoints()
	netPont = append(netPont, tcp4...)
	tcp6, err6 := enumTcp6Endpoints()
	netPont = append(netPont, tcp6...)
	udp4, err4u := enumUdp4Endpoints()
	netPont = append(netPont, udp4...)
	udp6, err6u := enumUdp6Endpoints()
	netPont = append(netPont, udp6...)

	if pid == -1 {
		return netPont, errors.Join(err4, err6, err4u, err6u)
	}
	upid := uint32(pid)
	var procPont []NetWorkEndpointItem
	for _, netP := range netPont {
		if netP.Pid == upid {
			procPont = append(procPont, netP)
		}
	}
	return procPont, errors.Join(err4, err6, err4u, err6u)
}

// Interfaces 枚举所有网络接口
func Interfaces() ([]InterfaceInfo, error) {
	ifaces, err := netapi.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("获取网络接口失败: %w", err)
	}
	result := make([]InterfaceInfo, 0, len(ifaces))
	for _, iface := range ifaces {
		mac := ""
		if len(iface.MAC) > 0 {
			mac = fmt.Sprintf("%02x", iface.MAC[0])
			for _, b := range iface.MAC[1:] {
				mac += fmt.Sprintf("-%02x", b)
			}
		}
		result = append(result, InterfaceInfo{
			Name:        iface.Name,
			Description: iface.Description,
			IP:          iface.IP,
			MAC:         mac,
			IsUp:        iface.IsUp,
			Speed:       iface.Speed,
		})
	}
	return result, nil
}

// Route 枚举路由表
func Route() (result []RouteEntry, err error) {
	// netapi.Route 底层使用 unsafe 指针操作 Windows API，可能 panic
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("路由表枚举 panic: %v", r)
			result = nil
		}
	}()
	routes, err := netapi.Route()
	if err != nil {
		return nil, fmt.Errorf("获取路由表失败: %w", err)
	}
	result = make([]RouteEntry, 0, len(routes))
	for _, r := range routes {
		result = append(result, RouteEntry{
			Destination: r.Destination.String(),
			NextHop:     r.NextHop.String(),
			Metric:      r.Metric,
		})
	}
	return result, nil
}
