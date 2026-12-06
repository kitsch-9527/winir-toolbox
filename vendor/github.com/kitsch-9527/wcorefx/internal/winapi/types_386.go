//go:build windows && 386

package winapi

import "unsafe"

// MemoryBasicInformation mirrors the Win32 MEMORY_BASIC_INFORMATION
// structure of a 32-bit process, which has no PartitionId field.
type MemoryBasicInformation struct {
	BaseAddress       uintptr
	AllocationBase    uintptr
	AllocationProtect uint32
	RegionSize        uintptr
	State             uint32
	Protect           uint32
	Type              uint32
}

// ObjectAttributes mirrors the NT OBJECT_ATTRIBUTES structure of a 32-bit
// process, which packs the fields without a gap.
type ObjectAttributes struct {
	Length                   uint32
	RootDirectory            Handle
	ObjectName               *UnicodeString
	Attributes               uint32
	SecurityDescriptor       unsafe.Pointer
	SecurityQualityOfService unsafe.Pointer
}
