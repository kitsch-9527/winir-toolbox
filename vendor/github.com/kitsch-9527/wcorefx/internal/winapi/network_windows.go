//go:build windows

package winapi

import "unsafe"

// The calls that Windows Vista introduced, and the filter platform that
// came with it. They go through the lazy loading of Proc, because a version
// of Windows without them must report the absence as an error.

var (
	procGetIfEntry2            = NewProc("iphlpapi.dll", "GetIfEntry2", ConvErrnoReturn)
	procGetIPNetTable2         = NewProc("iphlpapi.dll", "GetIpNetTable2", ConvErrnoReturn)
	procGetIPForwardTable2     = NewProc("iphlpapi.dll", "GetIpForwardTable2", ConvErrnoReturn)
	procFreeMibTable           = NewProc("iphlpapi.dll", "FreeMibTable")
	procFwpmEngineOpen         = NewProc("fwpuclnt.dll", "FwpmEngineOpen0", ConvErrnoReturn)
	procFwpmEngineClose        = NewProc("fwpuclnt.dll", "FwpmEngineClose0")
	procFwpmFreeMemory         = NewProc("fwpuclnt.dll", "FwpmFreeMemory0")
	procFwpmCalloutCreateEnum  = NewProc("fwpuclnt.dll", "FwpmCalloutCreateEnumHandle0", ConvErrnoReturn)
	procFwpmCalloutDestroyEnum = NewProc("fwpuclnt.dll", "FwpmCalloutDestroyEnumHandle0")
	procFwpmCalloutEnum        = NewProc("fwpuclnt.dll", "FwpmCalloutEnum0", ConvErrnoReturn)
	procFwpmCalloutGetByKey    = NewProc("fwpuclnt.dll", "FwpmCalloutGetByKey0", ConvErrnoReturn)
	procFwpmFilterCreateEnum   = NewProc("fwpuclnt.dll", "FwpmFilterCreateEnumHandle0", ConvErrnoReturn)
	procFwpmFilterDestroyEnum  = NewProc("fwpuclnt.dll", "FwpmFilterDestroyEnumHandle0")
	procFwpmFilterEnum         = NewProc("fwpuclnt.dll", "FwpmFilterEnum0", ConvErrnoReturn)
	procFwpmFilterGetByKey     = NewProc("fwpuclnt.dll", "FwpmFilterGetByKey0", ConvErrnoReturn)
)

// GetIfEntry2 fills row with the state of the interface that it names.
func GetIfEntry2(row unsafe.Pointer) error {
	return procGetIfEntry2.Call(uintptr(row))
}

// GetIPNetTable2 fills table with the neighbours of the address family.
func GetIPNetTable2(family uint32, table *unsafe.Pointer) error {
	return procGetIPNetTable2.Call(uintptr(family), uintptr(unsafe.Pointer(table)))
}

// GetIPForwardTable2 fills table with the routes of the address family.
func GetIPForwardTable2(family uint32, table *unsafe.Pointer) error {
	return procGetIPForwardTable2.Call(uintptr(family), uintptr(unsafe.Pointer(table)))
}

// FreeMibTable releases the table that one of the calls of iphlpapi
// returned.
func FreeMibTable(table unsafe.Pointer) {
	_ = procFreeMibTable.Call(uintptr(table))
}

// FwpmEngineOpen opens a session with the filter engine.
func FwpmEngineOpen(serverName *uint16, authnService uint32, authIdentity *byte, session unsafe.Pointer, engine *Handle) error {
	return procFwpmEngineOpen.Call(
		uintptr(unsafe.Pointer(serverName)),
		uintptr(authnService),
		uintptr(unsafe.Pointer(authIdentity)),
		uintptr(session),
		uintptr(unsafe.Pointer(engine)),
	)
}

// FwpmEngineClose closes a session with the filter engine.
func FwpmEngineClose(engine Handle) error {
	return procFwpmEngineClose.Call(uintptr(engine))
}

// FwpmFreeMemory releases the memory that the filter platform allocated.
func FwpmFreeMemory(p unsafe.Pointer) {
	_ = procFwpmFreeMemory.Call(uintptr(p))
}

// FwpmCalloutCreateEnumHandle returns an enumeration of the callouts of the
// engine.
func FwpmCalloutCreateEnumHandle(engine Handle, template unsafe.Pointer, enum *Handle) error {
	return procFwpmCalloutCreateEnum.Call(
		uintptr(engine),
		uintptr(template),
		uintptr(unsafe.Pointer(enum)),
	)
}

// FwpmCalloutDestroyEnumHandle closes an enumeration of callouts.
func FwpmCalloutDestroyEnumHandle(engine, enum Handle) error {
	return procFwpmCalloutDestroyEnum.Call(uintptr(engine), uintptr(enum))
}

// FwpmCalloutEnum reads up to numEntries callouts into entries.
func FwpmCalloutEnum(engine, enum Handle, numEntries uint32, entries unsafe.Pointer, numReturned *uint32) error {
	return procFwpmCalloutEnum.Call(
		uintptr(engine),
		uintptr(enum),
		uintptr(numEntries),
		uintptr(entries),
		uintptr(unsafe.Pointer(numReturned)),
	)
}

// FwpmCalloutGetByKey returns the callout that key names.
func FwpmCalloutGetByKey(engine Handle, key unsafe.Pointer, callout unsafe.Pointer) error {
	return procFwpmCalloutGetByKey.Call(
		uintptr(engine),
		uintptr(key),
		uintptr(callout),
	)
}

// FwpmFilterCreateEnumHandle returns an enumeration of the filters of the
// engine.
func FwpmFilterCreateEnumHandle(engine Handle, template unsafe.Pointer, enum *Handle) error {
	return procFwpmFilterCreateEnum.Call(
		uintptr(engine),
		uintptr(template),
		uintptr(unsafe.Pointer(enum)),
	)
}

// FwpmFilterDestroyEnumHandle closes an enumeration of filters.
func FwpmFilterDestroyEnumHandle(engine, enum Handle) error {
	return procFwpmFilterDestroyEnum.Call(uintptr(engine), uintptr(enum))
}

// FwpmFilterEnum reads up to numEntries filters into entries.
func FwpmFilterEnum(engine, enum Handle, numEntries uint32, entries unsafe.Pointer, numReturned *uint32) error {
	return procFwpmFilterEnum.Call(
		uintptr(engine),
		uintptr(enum),
		uintptr(numEntries),
		uintptr(entries),
		uintptr(unsafe.Pointer(numReturned)),
	)
}

// FwpmFilterGetByKey returns the filter that key names.
func FwpmFilterGetByKey(engine Handle, key unsafe.Pointer, filter unsafe.Pointer) error {
	return procFwpmFilterGetByKey.Call(
		uintptr(engine),
		uintptr(key),
		uintptr(filter),
	)
}
