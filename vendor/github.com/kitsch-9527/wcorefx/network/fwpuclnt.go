//go:build windows

package network

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
)

// FwpmDisplayData0 mirrors the Win32 FWPM_DISPLAY_DATA0 structure.
type FwpmDisplayData0 struct {
	Name        *uint16
	Description *uint16
}

// FwpmSession0 mirrors the Win32 FWPM_SESSION0 structure.
type FwpmSession0 struct {
	SessionKey           windows.GUID
	DisplayData          FwpmDisplayData0
	Flags                uint32
	TxnWaitTimeoutMillis uint32
	ProcessID            uint32
	SID                  *windows.SID
	Username             *uint16
	KernelMode           uint8
}

// FwpByteBlob mirrors the Win32 FWP_BYTE_BLOB structure.
type FwpByteBlob struct {
	Size uint32
	Data *uint8
}

// LayerID identifies a layer of the filter platform.
type LayerID windows.GUID

// SublayerID identifies a sublayer of the filter platform.
type SublayerID windows.GUID

// FieldID identifies a field of a layer of the filter platform.
type FieldID windows.GUID

// RuleID identifies a rule of the filter platform.
type RuleID windows.GUID

// ProviderID identifies a provider of the filter platform.
type ProviderID windows.GUID

// FwpmFilterFlags holds the flags of a filter.
type FwpmFilterFlags uint32

const (
	FwpmFilterFlagsPersistent FwpmFilterFlags = 1 << iota
	FwpmFilterFlagsBootTime
	FwpmFilterFlagsHasProviderContext
	FwpmFilterFlagsClearActionRight
	FwpmFilterFlagsPermitIfCalloutUnregistered
	FwpmFilterFlagsDisabled
	FwpmFilterFlagsIndexed
)

// Action is what the filter engine does with a packet that a filter matches.
type Action uint32

const (
	ActionBlock              Action = 0x1001
	ActionPermit             Action = 0x1002
	ActionCalloutTerminating Action = 0x5003
	ActionCalloutInspection  Action = 0x6004
	ActionCalloutUnknown     Action = 0x4005
)

// FwpmAction0 mirrors the Win32 FWPM_ACTION0 structure.
type FwpmAction0 struct {
	Type Action
	GUID windows.GUID
}

// DataType is the type of the value of a FwpValue0.
type DataType uint32

const (
	DataTypeEmpty                  DataType = 0
	DataTypeUint8                  DataType = 1
	DataTypeUint16                 DataType = 2
	DataTypeUint32                 DataType = 3
	DataTypeUint64                 DataType = 4
	DataTypeByteArray16            DataType = 11
	DataTypeByteBlob               DataType = 12
	DataTypeSID                    DataType = 13
	DataTypeSecurityDescriptor     DataType = 14
	DataTypeTokenInformation       DataType = 15
	DataTypeTokenAccessInformation DataType = 16
	DataTypeV4AddrMask             DataType = 256
	DataTypeV6AddrMask             DataType = 257
	DataTypeRange                  DataType = 258
)

// FwpValue0 mirrors the Win32 FWP_VALUE0 structure.
type FwpValue0 struct {
	Type  DataType
	Value uintptr
}

// MatchType is the operator with which a condition compares a field.
type MatchType uint32

const (
	MatchTypeEqual MatchType = iota
	MatchTypeGreater
	MatchTypeLess
	MatchTypeGreaterOrEqual
	MatchTypeLessOrEqual
	MatchTypeRange
	MatchTypeFlagsAllSet
	MatchTypeFlagsAnySet
	MatchTypeFlagsNoneSet
	MatchTypeEqualCaseInsensitive
	MatchTypeNotEqual
	MatchTypePrefix
	MatchTypeNotPrefix
)

// String returns the name of the operator.
func (m MatchType) String() string {
	switch m {
	case MatchTypeEqual:
		return "=="
	case MatchTypeGreater:
		return ">"
	case MatchTypeLess:
		return "<"
	case MatchTypeGreaterOrEqual:
		return ">="
	case MatchTypeLessOrEqual:
		return "<="
	case MatchTypeRange:
		return "in"
	case MatchTypeFlagsAllSet:
		return "F[all]"
	case MatchTypeFlagsAnySet:
		return "F[any]"
	case MatchTypeFlagsNoneSet:
		return "F[none]"
	case MatchTypeEqualCaseInsensitive:
		return "i=="
	case MatchTypeNotEqual:
		return "!="
	case MatchTypePrefix:
		return "pfx"
	case MatchTypeNotPrefix:
		return "!pfx"
	default:
		return fmt.Sprintf("MatchType(%d)", m)
	}
}

// Match is a condition of a filter: a field, an operator and a value.
type Match struct {
	Field FieldID
	Op    MatchType
	Value any
}

// String returns the field, the operator and the value of the condition.
func (m Match) String() string {
	return fmt.Sprintf("%v %s %v (%T)", m.Field, m.Op, m.Value, m.Value)
}

// FwpmFilterCondition0 mirrors the Win32 FWPM_FILTER_CONDITION0 structure.
type FwpmFilterCondition0 struct {
	FieldKey  FieldID
	MatchType MatchType
	Value     struct {
		Type  DataType
		Value uintptr
	}
}

// FwpmCallout0 mirrors the Win32 FWPM_CALLOUT0 structure.
type FwpmCallout0 struct {
	CalloutKey   windows.GUID
	DisplayData  FwpmDisplayData0
	Flags        FwpmFilterFlags
	ProviderKey  *windows.GUID
	ProviderData FwpByteBlob
	LayerKey     LayerID
	CalloutID    uint32
}

// FwpmFilter0 mirrors the Win32 FWPM_FILTER0 structure.
type FwpmFilter0 struct {
	FilterKey           windows.GUID
	DisplayData         FwpmDisplayData0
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

// ToGo returns the callout as a value of the package.
func (c *FwpmCallout0) ToGo() FwpmCallout {
	return FwpmCallout{
		CalloutKey:   c.CalloutKey,
		CalloutID:    c.CalloutID,
		Name:         windows.UTF16PtrToString(c.DisplayData.Name),
		Description:  windows.UTF16PtrToString(c.DisplayData.Description),
		Flags:        c.Flags,
		ProviderKey:  c.ProviderKey,
		ProviderData: c.ProviderData,
		LayerKey:     c.LayerKey,
	}
}

// ToGo returns the filter as a value of the package.
func (f *FwpmFilter0) ToGo() FwpmFilter {
	return FwpmFilter{
		FilterKey:           f.FilterKey,
		Name:                windows.UTF16PtrToString(f.DisplayData.Name),
		Description:         windows.UTF16PtrToString(f.DisplayData.Description),
		Flags:               f.Flags,
		ProviderKey:         f.ProviderKey,
		ProviderData:        f.ProviderData,
		LayerKey:            f.LayerKey,
		SublayerKey:         f.SublayerKey,
		Weight:              f.Weight,
		NumFilterConditions: f.NumFilterConditions,
		FilterConditions:    f.FilterConditions,
		Action:              f.Action,
		RawContext:          f.RawContext,
		ProviderContextKey:  f.ProviderContextKey,
		Reserved:            f.Reserved,
		FilterID:            f.FilterID,
		EffectiveWeight:     f.EffectiveWeight,
	}
}

// FwpmEngineOpen opens a session with the filter engine.
func FwpmEngineOpen(serverName *uint16, authnService uint32, authIdentity *byte, session *FwpmSession0) (windows.Handle, error) {
	var engineHandle windows.Handle
	err := winapi.FwpmEngineOpen(serverName, authnService, authIdentity, unsafe.Pointer(session), &engineHandle)
	return engineHandle, err
}

// FwpmEngineClose closes a session with the filter engine.
func FwpmEngineClose(engineHandle windows.Handle) error {
	return winapi.FwpmEngineClose(engineHandle)
}

// FwpmFreeMemory releases memory that the filter platform allocated.
func FwpmFreeMemory(p unsafe.Pointer) {
	winapi.FwpmFreeMemory(p)
}

// FwpmCalloutCreateEnumHandle returns an enumeration of the callouts.
func FwpmCalloutCreateEnumHandle(engineHandle windows.Handle, enumTemplate *byte) (windows.Handle, error) {
	var enumHandle windows.Handle
	err := winapi.FwpmCalloutCreateEnumHandle(engineHandle, unsafe.Pointer(enumTemplate), &enumHandle)
	return enumHandle, err
}

// FwpmCalloutDestroyEnumHandle closes an enumeration of callouts.
func FwpmCalloutDestroyEnumHandle(engineHandle, enumHandle windows.Handle) error {
	return winapi.FwpmCalloutDestroyEnumHandle(engineHandle, enumHandle)
}

// FwpmCalloutEnum reads the callouts of an enumeration.
func FwpmCalloutEnum(engineHandle, enumHandle windows.Handle, numEntries uint32, entries ***FwpmCallout0, numReturned *uint32) error {
	return winapi.FwpmCalloutEnum(engineHandle, enumHandle, numEntries, unsafe.Pointer(entries), numReturned)
}

// FwpmCalloutGetByKey returns the callout that key identifies.
func FwpmCalloutGetByKey(engineHandle windows.Handle, key *windows.GUID, callout ***FwpmCallout0) error {
	return winapi.FwpmCalloutGetByKey(engineHandle, unsafe.Pointer(key), unsafe.Pointer(callout))
}

// FwpmFilterCreateEnumHandle returns an enumeration of the filters.
func FwpmFilterCreateEnumHandle(engineHandle windows.Handle, enumTemplate *byte) (windows.Handle, error) {
	var enumHandle windows.Handle
	err := winapi.FwpmFilterCreateEnumHandle(engineHandle, unsafe.Pointer(enumTemplate), &enumHandle)
	return enumHandle, err
}

// FwpmFilterDestroyEnumHandle closes an enumeration of filters.
func FwpmFilterDestroyEnumHandle(engineHandle, enumHandle windows.Handle) error {
	return winapi.FwpmFilterDestroyEnumHandle(engineHandle, enumHandle)
}

// FwpmFilterEnum reads the filters of an enumeration.
func FwpmFilterEnum(engineHandle, enumHandle windows.Handle, numEntries uint32, entries ***FwpmFilter0, numReturned *uint32) error {
	return winapi.FwpmFilterEnum(engineHandle, enumHandle, numEntries, unsafe.Pointer(entries), numReturned)
}

// FwpmFilterGetByKey returns the filter that key identifies.
func FwpmFilterGetByKey(engineHandle windows.Handle, key *windows.GUID, filter ***FwpmFilter0) error {
	return winapi.FwpmFilterGetByKey(engineHandle, unsafe.Pointer(key), unsafe.Pointer(filter))
}
