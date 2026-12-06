package pefile

import (
	"encoding/binary"
	"fmt"
)

// ImportDescriptor is a library that a PE file imports from.
type ImportDescriptor struct {
	// DllName is the name of the library.
	DllName string
	// Functions are the functions that the file imports from it.
	Functions []ImportedFunction
}

// ImportedFunction is a function that a PE file imports.
type ImportedFunction struct {
	// Name is the name of the function, which is empty for a function
	// that the file imports by ordinal.
	Name string
	// Ordinal is the ordinal of a function that one imports by ordinal.
	Ordinal uint16
}

// ImageImportDescriptorRaw mirrors the Win32 IMAGE_IMPORT_DESCRIPTOR
// structure.
type ImageImportDescriptorRaw struct {
	OriginalFirstThunk uint32
	TimeDateStamp      uint32
	ForwarderChain     uint32
	Name               uint32
	FirstThunk         uint32
}

const (
	// maxImportDescriptors bounds the libraries that one file imports
	// from.
	maxImportDescriptors = 4096
	// maxImportFunctions bounds the functions that one file imports from
	// one library.
	maxImportFunctions = 1 << 16
)

// Imports returns the libraries that the file imports from, with the
// functions that it imports from each.
func (f *File) Imports() ([]ImportDescriptor, error) {
	address, size := f.DataDirectory(1)
	if address == 0 && size == 0 {
		return nil, nil
	}
	offset, err := f.RVAtoOffset(address)
	if err != nil {
		return nil, err
	}

	var descriptors []ImageImportDescriptorRaw
	for i := 0; i < maxImportDescriptors; i++ {
		var raw ImageImportDescriptorRaw
		if err := f.readStruct(offset+uint32(i)*uint32(binary.Size(raw)), &raw); err != nil {
			return nil, fmt.Errorf("read the import descriptor %d: %w", i, err)
		}
		// A descriptor of zeros ends the table.
		if raw == (ImageImportDescriptorRaw{}) {
			break
		}
		descriptors = append(descriptors, raw)
	}
	if len(descriptors) == maxImportDescriptors {
		return nil, fmt.Errorf("the file imports from more than %d libraries", maxImportDescriptors)
	}

	imports := make([]ImportDescriptor, 0, len(descriptors))
	for _, descriptor := range descriptors {
		name, err := f.readStringAtRVA(descriptor.Name, maxStringLength)
		if err != nil {
			return nil, fmt.Errorf("read the name of an imported library: %w", err)
		}
		// The table of names comes first; a file may record only the
		// table of addresses, which the loader fills with addresses.
		thunk := descriptor.OriginalFirstThunk
		if thunk == 0 {
			thunk = descriptor.FirstThunk
		}
		functions, err := f.importedFunctions(thunk)
		if err != nil {
			return nil, fmt.Errorf("read the functions imported from %s: %w", name, err)
		}
		imports = append(imports, ImportDescriptor{DllName: name, Functions: functions})
	}
	return imports, nil
}

// importedFunctions reads the array of thunks at rva.
func (f *File) importedFunctions(rva uint32) ([]ImportedFunction, error) {
	if rva == 0 {
		return nil, nil
	}
	offset, err := f.RVAtoOffset(rva)
	if err != nil {
		return nil, err
	}
	entrySize := uint32(4)
	ordinalFlag := uint64(1) << 31
	if f.Is64() {
		entrySize = 8
		ordinalFlag = 1 << 63
	}

	functions := make([]ImportedFunction, 0, 16)
	buffer := make([]byte, entrySize)
	for i := 0; i < maxImportFunctions; i++ {
		if err := f.read(offset+uint32(i)*entrySize, buffer); err != nil {
			return nil, err
		}
		value := uint64(binary.LittleEndian.Uint32(buffer))
		if entrySize == 8 {
			value |= uint64(binary.LittleEndian.Uint32(buffer[4:])) << 32
		}
		if value == 0 {
			return functions, nil
		}
		if value&ordinalFlag != 0 {
			functions = append(functions, ImportedFunction{Ordinal: uint16(value & 0xffff)})
			continue
		}
		name, err := f.importedName(uint32(value))
		if err != nil {
			return nil, err
		}
		functions = append(functions, ImportedFunction{Name: name})
	}
	return nil, fmt.Errorf("the file imports more than %d functions from one library", maxImportFunctions)
}

// importedName reads the name that a thunk points at: a hint of two bytes
// and a string that ends with a null byte.
func (f *File) importedName(rva uint32) (string, error) {
	offset, err := f.RVAtoOffset(rva)
	if err != nil {
		return "", err
	}
	return f.readString(offset+2, maxStringLength)
}
