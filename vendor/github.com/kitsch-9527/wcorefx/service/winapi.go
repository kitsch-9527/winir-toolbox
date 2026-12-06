//go:build windows

package service

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// enumServiceStatusProcess mirrors the Win32 ENUM_SERVICE_STATUS_PROCESSW
// structure.
type enumServiceStatusProcess struct {
	ServiceName      *uint16
	DisplayName      *uint16
	ServiceType      uint32
	CurrentState     uint32
	ControlsAccepted uint32
	Win32ExitCode    uint32
	ServiceSpecific  uint32
	CheckPoint       uint32
	WaitHint         uint32
	ProcessID        uint32
	ServiceFlags     uint32
}

// serviceStatusProcess mirrors the Win32 SERVICE_STATUS_PROCESS structure.
type serviceStatusProcess struct {
	ServiceType      uint32
	CurrentState     uint32
	ControlsAccepted uint32
	Win32ExitCode    uint32
	ServiceSpecific  uint32
	CheckPoint       uint32
	WaitHint         uint32
	ProcessID        uint32
	ServiceFlags     uint32
}

// queryServiceConfigW mirrors the Win32 QUERY_SERVICE_CONFIGW structure.
type queryServiceConfigW struct {
	ServiceType      uint32
	StartType        uint32
	ErrorControl     uint32
	TagID            uint32
	BinaryPathName   *uint16
	LoadOrderGroup   *uint16
	Dependencies     *uint16
	ServiceStartName *uint16
	DisplayName      *uint16
}

// openSCManager opens the service control manager.
func openSCManager(machineName, databaseName *uint16, desiredAccess uint32) (windows.Handle, error) {
	return windows.OpenSCManager(machineName, databaseName, desiredAccess)
}

// closeServiceHandle releases a handle of the service control manager.
func closeServiceHandle(h windows.Handle) error {
	return windows.CloseServiceHandle(h)
}

// openService opens a service of the service control manager.
func openService(scm windows.Handle, serviceName *uint16, desiredAccess uint32) (windows.Handle, error) {
	return windows.OpenService(scm, serviceName, desiredAccess)
}

// enumServicesStatusEx asks for the states of the services of a manager.
func enumServicesStatusEx(scm windows.Handle, infoLevel, serviceType, serviceState uint32,
	services *byte, bufSize uint32, bytesNeeded, servicesReturned, resumeHandle *uint32,
	groupName string) error {

	var groupNamePtr *uint16
	if groupName != "" {
		groupNamePtr, _ = windows.UTF16PtrFromString(groupName)
	}

	return windows.EnumServicesStatusEx(
		scm,
		infoLevel,
		serviceType,
		serviceState,
		services,
		bufSize,
		bytesNeeded,
		servicesReturned,
		resumeHandle,
		groupNamePtr,
	)
}

// queryServiceStatusEx asks for the state of one service.
func queryServiceStatusEx(h windows.Handle, status *serviceStatusProcess) error {
	var bytesNeeded uint32
	return windows.QueryServiceStatusEx(
		h,
		0, // SC_STATUS_PROCESS_INFO
		(*byte)(unsafe.Pointer(status)),
		uint32(unsafe.Sizeof(*status)),
		&bytesNeeded,
	)
}
