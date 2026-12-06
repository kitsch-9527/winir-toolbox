//go:build windows

package process

// Information classes of NtQueryObject and of NtQueryInformationProcess
// that this package queries.
const (
	objectTypeInformation = 2 // OBJECT_INFORMATION_CLASS

	// processProtectionLevel is the class ProcessProtectionLevelInformation
	// of NtQueryInformationProcess.
	processProtectionLevel = 61

	// fileTypeDisk is the FILE_TYPE_DISK that GetFileType reports.
	fileTypeDisk = 1
	// volumeNameDos makes GetFinalPathNameByHandle return a path with a
	// drive letter.
	volumeNameDos = 0
)

// processBasicInformation64 mirrors the PROCESS_BASIC_INFORMATION structure
// as a 64-bit process has it.
type processBasicInformation64 struct {
	Reserved1       uint64
	PebBaseAddress  uint64
	Reserved2       uint64
	Reserved3       uint64
	UniqueProcessID uint64
	Reserved4       uint64
}

// processEnvironmentBlock32 and processEnvironmentBlock64 hold the fields of
// the process environment block of a 32-bit and of a 64-bit process that this
// package reads.
type processEnvironmentBlock32 struct {
	Reserved1         [2]uint8
	BeingDebugged     uint8
	Reserved2         uint8
	Reserved3         [2]uint32
	Ldr               uint32
	ProcessParameters uint32
}

type processEnvironmentBlock64 struct {
	Reserved1         [2]uint8
	BeingDebugged     uint8
	Reserved2         uint8
	_                 [4]uint8
	Reserved3         [2]uint64
	Ldr               uint64
	ProcessParameters uint64
}

// rtlUserProcessParameters32 and rtlUserProcessParameters64 hold the fields
// of the RTL_USER_PROCESS_PARAMETERS structure of a 32-bit and of a 64-bit
// process that this package reads.
type rtlUserProcessParameters32 struct {
	Reserved1                      [16]uint8
	ConsoleHandle                  uint32
	ConsoleFlags                   uint32
	StdInputHandle                 uint32
	StdOutputHandle                uint32
	StdErrorHandle                 uint32
	CurrentDirectoryPathNameLength uint16
	_                              uint16
	CurrentDirectoryPathAddress    uint32
	CurrentDirectoryHandle         uint32
	DllPathNameLength              uint16
	_                              uint16
	DllPathAddress                 uint32
	ImagePathNameLength            uint16
	_                              uint16
	ImagePathAddress               uint32
	CommandLineLength              uint16
	_                              uint16
	CommandLineAddress             uint32
	EnvironmentAddress             uint32
}

type rtlUserProcessParameters64 struct {
	Reserved1                      [16]uint8
	ConsoleHandle                  uint64
	ConsoleFlags                   uint64
	StdInputHandle                 uint64
	StdOutputHandle                uint64
	StdErrorHandle                 uint64
	CurrentDirectoryPathNameLength uint16
	_                              uint16
	_                              uint32
	CurrentDirectoryPathAddress    uint64
	CurrentDirectoryHandle         uint64
	DllPathNameLength              uint16
	_                              uint16
	_                              uint32
	DllPathAddress                 uint64
	ImagePathNameLength            uint16
	_                              uint16
	_                              uint32
	ImagePathAddress               uint64
	CommandLineLength              uint16
	_                              uint16
	_                              uint32
	CommandLineAddress             uint64
	EnvironmentAddress             uint64
}

// systemHandleTableEntryInfoEx mirrors the Win32 SYSTEM_HANDLE_TABLE_ENTRY_INFO_EX
// structure. Its pointer-sized fields are the width of the calling process.
type systemHandleTableEntryInfoEx struct {
	Object                uintptr
	UniqueProcessID       uintptr
	HandleValue           uintptr
	GrantedAccess         uint32
	CreatorBackTraceIndex uint16
	ObjectTypeIndex       uint16
	HandleAttributes      uint32
	Reserved              uint32
}

// systemHandleInformationEx mirrors the Win32 SYSTEM_HANDLE_INFORMATION_EX
// structure, which the entries follow.
type systemHandleInformationEx struct {
	NumberOfHandles uintptr
	Reserved        uintptr
	Handles         [1]systemHandleTableEntryInfoEx
}
