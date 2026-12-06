package pefile

import (
	"fmt"
)

// ExportDirectory is the export table of a PE file.
type ExportDirectory struct {
	// DllName is the name that the file gives itself in the table.
	DllName string
	// Base is the ordinal of the first function.
	Base uint32
	// Functions are the functions that the file exports.
	Functions []ExportedFunction
}

// ExportedFunction is a function that a PE file exports.
type ExportedFunction struct {
	// Name is the name of the function, which is empty for a function that
	// the file exports by ordinal alone.
	Name string
	// Ordinal is the ordinal of the function.
	Ordinal uint32
	// Address is the address of the function relative to the image, or
	// the address of a string for a forwarder.
	Address uint32
}

// ImageExportDirectoryRaw mirrors the Win32 IMAGE_EXPORT_DIRECTORY
// structure.
type ImageExportDirectoryRaw struct {
	Characteristics       uint32
	TimeDateStamp         uint32
	MajorVersion          uint16
	MinorVersion          uint16
	Name                  uint32
	Base                  uint32
	NumberOfFunctions     uint32
	NumberOfNames         uint32
	AddressOfFunctions    uint32
	AddressOfNames        uint32
	AddressOfNameOrdinals uint32
}

// maxExportEntries bounds the tables that the export directory describes. A
// program with more functions than this is not one that this package reads.
const maxExportEntries = 1 << 20

// Exports returns the export table of the file, or nil when the file
// exports nothing.
func (f *File) Exports() (*ExportDirectory, error) {
	address, size := f.DataDirectory(0)
	if address == 0 && size == 0 {
		return nil, nil
	}
	offset, err := f.RVAtoOffset(address)
	if err != nil {
		return nil, err
	}
	var raw ImageExportDirectoryRaw
	if err := f.readStruct(offset, &raw); err != nil {
		return nil, fmt.Errorf("read the export directory: %w", err)
	}
	if raw.NumberOfFunctions > maxExportEntries || raw.NumberOfNames > maxExportEntries {
		return nil, fmt.Errorf("the export directory names %d functions and %d names, which is more than this package reads",
			raw.NumberOfFunctions, raw.NumberOfNames)
	}
	if raw.NumberOfNames > raw.NumberOfFunctions {
		return nil, fmt.Errorf("the export directory has more names (%d) than functions (%d)",
			raw.NumberOfNames, raw.NumberOfFunctions)
	}

	directory := &ExportDirectory{Base: raw.Base, Functions: make([]ExportedFunction, 0, raw.NumberOfFunctions)}
	if name, err := f.readStringAtRVA(raw.Name, maxStringLength); err == nil {
		directory.DllName = name
	}

	addresses, err := f.readUint32s(raw.AddressOfFunctions, raw.NumberOfFunctions)
	if err != nil {
		return nil, fmt.Errorf("read the addresses of the exported functions: %w", err)
	}
	names, err := f.readUint32s(raw.AddressOfNames, raw.NumberOfNames)
	if err != nil {
		return nil, fmt.Errorf("read the names of the exported functions: %w", err)
	}
	ordinals, err := f.readUint16s(raw.AddressOfNameOrdinals, raw.NumberOfNames)
	if err != nil {
		return nil, fmt.Errorf("read the ordinals of the exported functions: %w", err)
	}

	nameByIndex := make(map[uint32]string, raw.NumberOfNames)
	for i, index := range ordinals {
		// A name points at one of the functions, and a file that says
		// otherwise is malformed.
		if uint32(index) >= raw.NumberOfFunctions {
			return nil, fmt.Errorf("the name %d points at the function %d, and the table has %d", i, index, raw.NumberOfFunctions)
		}
		if name, err := f.readStringAtRVA(names[i], maxStringLength); err == nil {
			nameByIndex[uint32(index)] = name
		}
	}

	for i, address := range addresses {
		directory.Functions = append(directory.Functions, ExportedFunction{
			Name:    nameByIndex[uint32(i)],
			Ordinal: raw.Base + uint32(i),
			Address: address,
		})
	}
	return directory, nil
}
