//go:build windows

package network

import (
	"errors"
	"fmt"
	"io"
	"unsafe"

	"golang.org/x/sys/windows"
)

// ErrUnsupported reports that the version of Windows does not have what a
// call needs.
var ErrUnsupported = errors.New("not supported on this version of Windows")

// WfpSession keeps a session with the filter engine open for the calls that
// need one.
type WfpSession struct {
	engine windows.Handle
	closed bool
}

// NewWfpSession opens a session with the filter engine.
func NewWfpSession() (*WfpSession, error) {
	session := FwpmSession0{
		DisplayData: FwpmDisplayData0{
			Name: windows.StringToUTF16Ptr("wcorefx"),
		},
	}
	h, err := FwpmEngineOpen(nil, 10, nil, &session)
	if err != nil {
		if errors.Is(err, windows.ERROR_PROC_NOT_FOUND) || errors.Is(err, windows.ERROR_MOD_NOT_FOUND) {
			// Windows XP has no fwpuclnt.dll.
			return nil, fmt.Errorf("open the WFP engine: %w", ErrUnsupported)
		}
		return nil, fmt.Errorf("FwpmEngineOpen: %w", err)
	}
	return &WfpSession{engine: h}, nil
}

// Close releases the session.
func (s *WfpSession) Close() error {
	if s.closed {
		return nil
	}
	s.closed = true
	return FwpmEngineClose(s.engine)
}

var _ io.Closer = (*WfpSession)(nil)

// Callouts returns the callouts of the filter engine.
func (s *WfpSession) Callouts() ([]FwpmCallout, error) {
	enumH, err := FwpmCalloutCreateEnumHandle(s.engine, nil)
	if err != nil {
		return nil, fmt.Errorf("FwpmCalloutCreateEnumHandle: %w", err)
	}
	defer FwpmCalloutDestroyEnumHandle(s.engine, enumH)

	var array **FwpmCallout0
	var numEntries uint32
	err = FwpmCalloutEnum(s.engine, enumH, 0xFFFFFFFF, &array, &numEntries)
	if err != nil {
		return nil, fmt.Errorf("FwpmCalloutEnum: %w", err)
	}
	if numEntries == 0 {
		return nil, nil
	}

	entries := sliceFromArray(array, numEntries)
	defer FwpmFreeMemory(unsafe.Pointer(array))

	result := make([]FwpmCallout, 0, numEntries)
	for _, c := range entries {
		result = append(result, c.ToGo())
	}
	return result, nil
}

// Filters returns the filters of the filter engine.
func (s *WfpSession) Filters() ([]FwpmFilter, error) {
	enumH, err := FwpmFilterCreateEnumHandle(s.engine, nil)
	if err != nil {
		return nil, fmt.Errorf("FwpmFilterCreateEnumHandle: %w", err)
	}
	defer FwpmFilterDestroyEnumHandle(s.engine, enumH)

	var array **FwpmFilter0
	var numEntries uint32
	err = FwpmFilterEnum(s.engine, enumH, 0xFFFFFFFF, &array, &numEntries)
	if err != nil {
		return nil, fmt.Errorf("FwpmFilterEnum: %w", err)
	}
	if numEntries == 0 {
		return nil, nil
	}

	entries := sliceFromArray(array, numEntries)
	defer FwpmFreeMemory(unsafe.Pointer(array))

	result := make([]FwpmFilter, 0, numEntries)
	for _, f := range entries {
		result = append(result, f.ToGo())
	}
	return result, nil
}

// sliceFromArray converts a C-style array pointer to a Go slice.
func sliceFromArray[T any](array **T, count uint32) []*T {
	if count == 0 {
		return nil
	}
	return unsafe.Slice(array, int(count))
}
