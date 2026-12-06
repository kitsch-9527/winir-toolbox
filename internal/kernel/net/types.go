package net

// Protocol 网络协议类型。
type Protocol int

const (
	TCP Protocol = iota
	UDP
)

// IPVersion IP 版本号。
type IPVersion int

const (
	IPv4 IPVersion = 4
	IPv6 IPVersion = 6
)

// 兼容性常量
const (
	NetworkIPv4 = 4
	NetworkIPv6 = 6
	NetworkTCP  = 0
	NetworkUDP  = 1
)
