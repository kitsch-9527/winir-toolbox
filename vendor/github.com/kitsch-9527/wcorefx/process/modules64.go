//go:build windows && 386

package process

import (
	"encoding/binary"
	"errors"
	"fmt"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// Offsets of the fields of the 64-bit LDR_DATA_TABLE_ENTRY structure that
// this package reads.
const (
	loaderLinksOffset = 0x000 // InLoadOrderLinks
	loaderBaseOffset  = 0x030 // DllBase
	loaderSizeOffset  = 0x040 // SizeOfImage
	loaderPathOffset  = 0x048 // FullDllName, a UNICODE_STRING
	loaderNameOffset  = 0x058 // BaseDllName, a UNICODE_STRING

	// Offsets inside a 64-bit UNICODE_STRING.
	stringLengthOffset = 0
	stringBufferOffset = 8

	// maxLoaderEntries bounds the walk of a loader list that a corrupt or
	// changing process could make endless.
	maxLoaderEntries = 4096
)

// reader reads the memory of a process: the size bytes at address.
type reader func(address uint64, size uint) ([]byte, error)

// modules64 lists the modules of the 64-bit process that handle opens by
// following the loader list in its process environment block.
func modules64(handle windows.Handle) ([]Module, error) {
	peb, err := pebAddress64(handle)
	if err != nil {
		return nil, err
	}
	return loaderList(func(address uint64, size uint) ([]byte, error) {
		return readMemory64(handle, address, size)
	}, peb)
}

// loaderList returns the modules that the process with the 64-bit process
// environment block peb has loaded. It follows the list that the loader
// data of the process records.
func loaderList(read reader, peb uint64) ([]Module, error) {
	// The process environment block records the loader data at 0x018,
	// which records the list of modules in load order at 0x010.
	loader, err := readUint64(read, peb+0x018)
	if err != nil {
		return nil, fmt.Errorf("read the loader data at %#x: %w", peb+0x018, err)
	}
	if loader == 0 {
		return nil, errors.New("the process has no loader data")
	}
	head, err := readUint64(read, loader+0x010)
	if err != nil {
		return nil, fmt.Errorf("read the loader list at %#x: %w", loader+0x010, err)
	}
	if head == 0 {
		return nil, errors.New("the process has no loader list")
	}
	// The head holds the links of the list itself, and its forward link is
	// the first module.
	first, err := readUint64(read, head)
	if err != nil {
		return nil, fmt.Errorf("read the first entry of the loader list at %#x: %w", head, err)
	}
	if first == head {
		// The list points back at its head, so it holds no module.
		return nil, nil
	}
	return walkLoaderList(read, head, first)
}

// walkLoaderList follows the list of loader entries that starts at first and
// that ends with a link to the head of the list. Every entry starts with its
// links.
func walkLoaderList(read reader, head, first uint64) ([]Module, error) {
	modules := make([]Module, 0, 16)
	for entry, count := first, 0; count < maxLoaderEntries; count++ {
		module, err := loaderEntry(read, entry)
		if err != nil {
			return nil, err
		}
		modules = append(modules, module)

		next, err := readUint64(read, entry+loaderLinksOffset)
		if err != nil {
			return nil, fmt.Errorf("read the next entry at %#x: %w", entry, err)
		}
		switch next {
		case head:
			return modules, nil
		case entry, 0:
			return nil, fmt.Errorf("the loader list is corrupt at %#x", entry)
		}
		entry = next
	}
	return nil, fmt.Errorf("the loader list has more than %d entries", maxLoaderEntries)
}

// loaderEntry describes the module of the loader entry at entry.
func loaderEntry(read reader, entry uint64) (Module, error) {
	base, err := readUint64(read, entry+loaderBaseOffset)
	if err != nil {
		return Module{}, fmt.Errorf("read the base address at %#x: %w", entry+loaderBaseOffset, err)
	}
	size, err := readUint32(read, entry+loaderSizeOffset)
	if err != nil {
		return Module{}, fmt.Errorf("read the image size at %#x: %w", entry+loaderSizeOffset, err)
	}
	path, err := readUnicodeString(read, entry+loaderPathOffset)
	if err != nil {
		return Module{}, fmt.Errorf("read the path at %#x: %w", entry+loaderPathOffset, err)
	}
	name, err := readUnicodeString(read, entry+loaderNameOffset)
	if err != nil {
		return Module{}, fmt.Errorf("read the name at %#x: %w", entry+loaderNameOffset, err)
	}
	if name == "" && path != "" {
		name = filepath.Base(path)
	}
	if name == "" {
		name = fmt.Sprintf("module_%X", base)
	}
	return Module{Base: base, Size: size, Path: path, Name: name}, nil
}

// readUnicodeString reads the 64-bit UNICODE_STRING at address and returns
// the string that it names.
func readUnicodeString(read reader, address uint64) (string, error) {
	length, err := readUint16(read, address+stringLengthOffset)
	if err != nil {
		return "", err
	}
	if length == 0 {
		return "", nil
	}
	buffer, err := readUint64(read, address+stringBufferOffset)
	if err != nil {
		return "", err
	}
	data, err := read(buffer, uint(length))
	if err != nil {
		return "", err
	}
	return decodeUTF16(data), nil
}

// readUint16, readUint32 and readUint64 return the number at address in the
// memory that read reads.
func readUint16(read reader, address uint64) (uint16, error) {
	data, err := read(address, 2)
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint16(data), nil
}

func readUint32(read reader, address uint64) (uint32, error) {
	data, err := read(address, 4)
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint32(data), nil
}

func readUint64(read reader, address uint64) (uint64, error) {
	data, err := read(address, 8)
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint64(data), nil
}
