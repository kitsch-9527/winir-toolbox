package pefile

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

// maxStringLength bounds the strings that the file records. A name of a
// function or of a library is far shorter than this.
const maxStringLength = 4096

// readStruct reads the structure that v points at from offset.
func (f *File) readStruct(offset uint32, v any) error {
	size := binary.Size(v)
	if size <= 0 {
		return fmt.Errorf("the size of %T is not known", v)
	}
	buffer := make([]byte, size)
	if err := f.read(offset, buffer); err != nil {
		return err
	}
	return binary.Read(bytes.NewReader(buffer), binary.LittleEndian, v)
}

// readUint32s reads count 32-bit numbers that start at rva.
func (f *File) readUint32s(rva uint32, count uint32) ([]uint32, error) {
	if count == 0 {
		return nil, nil
	}
	offset, err := f.RVAtoOffset(rva)
	if err != nil {
		return nil, err
	}
	buffer := make([]byte, 4*int(count))
	if err := f.read(offset, buffer); err != nil {
		return nil, err
	}
	numbers := make([]uint32, count)
	for i := range numbers {
		numbers[i] = binary.LittleEndian.Uint32(buffer[4*i:])
	}
	return numbers, nil
}

// readUint16s reads count 16-bit numbers that start at rva.
func (f *File) readUint16s(rva uint32, count uint32) ([]uint16, error) {
	if count == 0 {
		return nil, nil
	}
	offset, err := f.RVAtoOffset(rva)
	if err != nil {
		return nil, err
	}
	buffer := make([]byte, 2*int(count))
	if err := f.read(offset, buffer); err != nil {
		return nil, err
	}
	numbers := make([]uint16, count)
	for i := range numbers {
		numbers[i] = binary.LittleEndian.Uint16(buffer[2*i:])
	}
	return numbers, nil
}

// readStringAtRVA reads the string that ends with a null byte at rva, and
// returns an error when it is longer than max.
func (f *File) readStringAtRVA(rva uint32, max int) (string, error) {
	offset, err := f.RVAtoOffset(rva)
	if err != nil {
		return "", err
	}
	return f.readString(offset, max)
}

// readString reads the string that ends with a null byte at offset. It
// reads in chunks, so that a string that a malformed file does not end costs
// a bounded number of reads.
func (f *File) readString(offset uint32, max int) (string, error) {
	const chunk = 64
	buffer := make([]byte, chunk)
	text := make([]byte, 0, chunk)
	for len(text) < max {
		length := chunk
		if rest := max - len(text); rest < length {
			length = rest
		}
		if err := f.read(offset+uint32(len(text)), buffer[:length]); err != nil {
			return "", err
		}
		if end := bytes.IndexByte(buffer[:length], 0); end >= 0 {
			return string(append(text, buffer[:end]...)), nil
		}
		text = append(text, buffer[:length]...)
	}
	return "", fmt.Errorf("the string at offset %#x does not end within %d bytes", offset, max)
}
