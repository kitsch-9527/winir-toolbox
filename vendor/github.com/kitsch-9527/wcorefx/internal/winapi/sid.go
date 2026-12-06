//go:build windows

package winapi

import (
	"errors"

	"golang.org/x/sys/windows"
)

// LookupSIDAccount resolves sid to the domain and the name of the account
// it identifies.
func LookupSIDAccount(sid *windows.SID) (domain, name string, err error) {
	domain, name, _, err = lookupSIDAccount(sid)
	return
}

// LookupSIDAccountEx also returns the type of the account, a SID_NAME_USE
// value.
func LookupSIDAccountEx(sid *windows.SID) (domain, name string, sidType uint32, err error) {
	return lookupSIDAccount(sid)
}

// lookupSIDAccount calls LookupAccountSid for sid on the local system. It
// first asks for the sizes of the names, then fetches them.
func lookupSIDAccount(sid *windows.SID) (domain, name string, sidType uint32, err error) {
	var nameSize, domainSize uint32
	err = windows.LookupAccountSid(nil, sid, nil, &nameSize, nil, &domainSize, &sidType)
	if err != nil && !errors.Is(err, windows.ERROR_INSUFFICIENT_BUFFER) {
		return "", "", 0, err
	}

	// An account can be reported without a name or a domain, in which
	// case the size is zero. The buffers are never empty, because the
	// call needs a pointer to each of them.
	nameBuf, domainBuf := utf16Buffer(nameSize), utf16Buffer(domainSize)
	nameCap, domainCap := uint32(len(nameBuf)), uint32(len(domainBuf))
	err = windows.LookupAccountSid(
		nil, sid,
		&nameBuf[0], &nameCap,
		&domainBuf[0], &domainCap,
		&sidType,
	)
	if err != nil {
		return "", "", 0, err
	}
	return windows.UTF16ToString(domainBuf), windows.UTF16ToString(nameBuf), sidType, nil
}

// utf16Buffer returns a buffer of size UTF-16 units that is usable even
// when size is zero.
func utf16Buffer(size uint32) []uint16 {
	if size == 0 {
		size = 1
	}
	return make([]uint16, size)
}
