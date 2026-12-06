//go:build windows

//lint:file-ignore ST1003 the names of the Windows API keep their spelling

package security

import (
	"unsafe"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
	"golang.org/x/sys/windows"
)

const (
	// _CMSG_SIGNER_INFO_PARAM is the parameter that holds the signers of a
	// message, and _CMSG_SIGNER_UNAUTH_ATTR_PARAM the one that holds the
	// attributes that no signer signed.
	_CMSG_SIGNER_INFO_PARAM        = 6
	_CMSG_SIGNER_UNAUTH_ATTR_PARAM = 10
)

// closeCryptMsg releases a message of the signature API.
func closeCryptMsg(hMsg uintptr) {
	_ = winapi.CryptMsgClose(windows.Handle(hMsg))
}

// cryptMsgGetParam returns the raw parameter data of a message. The first
// call asks for the size of the data, and the second one fetches it.
func cryptMsgGetParam(hMsg uintptr, paramType uint32, index uint32) ([]byte, error) {
	var size uint32
	if err := winapi.CryptMsgGetParam(windows.Handle(hMsg), paramType, index, nil, &size); err != nil {
		return nil, err
	}
	if size == 0 {
		return nil, nil
	}
	buf := make([]byte, size)
	if err := winapi.CryptMsgGetParam(windows.Handle(hMsg), paramType, index, unsafe.Pointer(&buf[0]), &size); err != nil {
		return nil, err
	}
	return buf[:size], nil
}
