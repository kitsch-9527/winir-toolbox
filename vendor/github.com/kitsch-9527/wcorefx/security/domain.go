//go:build windows

package security

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// JoinStatus is the kind of network a computer has joined.
type JoinStatus uint32

const (
	JoinStatusUnknown   JoinStatus = 0 // NETSETUP_JOIN_STATUS_UNKNOWN_STATUS
	JoinStatusUnjoined  JoinStatus = 1 // NETSETUP_JOIN_STATUS_UNJOINED
	JoinStatusWorkgroup JoinStatus = 2 // NETSETUP_JOIN_STATUS_WORKGROUP
	JoinStatusDomain    JoinStatus = 3 // NETSETUP_JOIN_STATUS_DOMAIN
)

// String returns the name of the join status.
func (s JoinStatus) String() string {
	switch s {
	case JoinStatusUnknown:
		return "unknown"
	case JoinStatusUnjoined:
		return "unjoined"
	case JoinStatusWorkgroup:
		return "workgroup"
	case JoinStatusDomain:
		return "domain"
	}
	return fmt.Sprintf("JoinStatus(%d)", uint32(s))
}

// Domain is the domain or workgroup that a computer has joined.
type Domain struct {
	// Name is the name of the domain or workgroup.
	Name string
	// Status reports whether Name is a domain, a workgroup or nothing.
	Status JoinStatus
}

// DomainInfo returns the domain or workgroup that the local computer has
// joined.
func DomainInfo() (Domain, error) {
	var name *uint16
	var status uint32
	if err := windows.NetGetJoinInformation(nil, &name, &status); err != nil {
		return Domain{}, fmt.Errorf("query domain join information: %w", err)
	}
	defer windows.NetApiBufferFree((*byte)(unsafe.Pointer(name)))

	return Domain{Name: windows.UTF16PtrToString(name), Status: JoinStatus(status)}, nil
}
