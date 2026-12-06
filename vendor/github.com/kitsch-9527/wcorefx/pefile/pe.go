// Package pefile reads Portable Executable files, the format of the
// programs and the libraries of Windows.
//
// The package reads the headers and the sections of a file through
// debug/pe, and it parses the tables that debug/pe leaves alone: the
// exports, the imports and the icons of a file. Counts and offsets that the
// file records are checked against its size before they are used, so that a
// malformed file reports an error instead of reading beyond the file.
//
// # Security
//
// A PE file comes from an untrusted source wherever a program examines one
// that it did not build: a downloaded executable, a file of a suspect, a
// memory dump. The parser treats every count, offset and length as hostile,
// bounds its loops and caps its allocations.
package pefile

import (
	"debug/pe"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// File is a file in the Portable Executable format.
type File struct {
	// file holds the headers and the sections that debug/pe parsed.
	file *pe.File
	// reader reads the content of the file.
	reader io.ReaderAt
	// closer releases the file that Open opened, and is nil for a reader.
	closer io.Closer
	// sections holds the sections in the order of the file.
	sections []Section
}

// Open opens the file at path and reads its headers.
func Open(path string) (*File, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	f, err := New(file)
	if err != nil {
		file.Close()
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	f.closer = file
	return f, nil
}

// New reads the headers of the file that r reads. The caller closes r.
func New(r io.ReaderAt) (*File, error) {
	parsed, err := pe.NewFile(r)
	if err != nil {
		return nil, err
	}
	f := &File{file: parsed, reader: r}
	for _, section := range parsed.Sections {
		f.sections = append(f.sections, Section{
			Name:           strings.TrimRight(section.Name, "\x00"),
			VirtualAddress: section.VirtualAddress,
			VirtualSize:    section.VirtualSize,
			Size:           section.Size,
			Offset:         section.Offset,
		})
	}
	return f, nil
}

// Close releases the file that Open opened. It reports no error for a file
// that New read from a reader.
func (f *File) Close() error {
	if f.closer == nil {
		return nil
	}
	err := f.closer.Close()
	f.closer = nil
	return err
}

// Is64 reports whether the image has the format of a 64-bit program, PE32+.
func (f *File) Is64() bool {
	_, ok := f.file.OptionalHeader.(*pe.OptionalHeader64)
	return ok
}

// Sections returns the sections of the file in the order of the file.
func (f *File) Sections() []Section {
	return append([]Section(nil), f.sections...)
}

// DataDirectory returns the address and the size of the data directory at
// index. A file without data directories reports zero for both.
func (f *File) DataDirectory(index int) (address, size uint32) {
	var directories []pe.DataDirectory
	switch header := f.file.OptionalHeader.(type) {
	case *pe.OptionalHeader64:
		directories = header.DataDirectory[:]
	case *pe.OptionalHeader32:
		directories = header.DataDirectory[:]
	default:
		return 0, 0
	}
	if index < 0 || index >= len(directories) {
		return 0, 0
	}
	return directories[index].VirtualAddress, directories[index].Size
}

// ErrRVA reports an address that no section of the file holds.
var ErrRVA = errors.New("the address lies outside every section")

// RVAtoOffset returns the offset in the file at which the data of rva lies.
func (f *File) RVAtoOffset(rva uint32) (uint32, error) {
	for _, section := range f.sections {
		size := section.VirtualSize
		if size == 0 {
			size = section.Size
		}
		if rva < section.VirtualAddress || uint64(rva) >= uint64(section.VirtualAddress)+uint64(size) {
			continue
		}
		offset := uint64(section.Offset) + uint64(rva-section.VirtualAddress)
		// The data of a section takes the smaller of the virtual and the
		// raw size in the file.
		if offset >= uint64(section.Offset)+uint64(section.Size) {
			return 0, fmt.Errorf("%w: the address %#x lies beyond the data of the section", ErrRVA, rva)
		}
		return uint32(offset), nil
	}
	return 0, fmt.Errorf("%w: %#x", ErrRVA, rva)
}

// read reads len(buffer) bytes at offset.
func (f *File) read(offset uint32, buffer []byte) error {
	_, err := f.reader.ReadAt(buffer, int64(offset))
	return err
}
