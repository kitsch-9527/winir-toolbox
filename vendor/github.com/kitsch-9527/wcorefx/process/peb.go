//go:build windows

package process

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"unsafe"

	"golang.org/x/sys/windows"
)

// readAccess is the access right that the methods need which read the
// memory of a process.
const readAccess = windows.PROCESS_QUERY_INFORMATION | windows.PROCESS_VM_READ

// CommandLine returns the command line with which the process was started,
// including the name of the executable. The result is the empty string for a
// process without a command line.
func (p *Process) CommandLine() (string, error) {
	var commandLine string
	err := p.readProcess(func(memory *processMemory) error {
		line, err := memory.text(memory.commandLine)
		commandLine = line
		return err
	})
	if err != nil {
		return "", fmt.Errorf("query command line of process %d: %w", p.pid, err)
	}
	return commandLine, nil
}

// WorkingDirectory returns the current directory of the process. The result
// is the empty string for a process without a current directory.
func (p *Process) WorkingDirectory() (string, error) {
	var directory string
	err := p.readProcess(func(memory *processMemory) error {
		path, err := memory.text(memory.currentDirectory)
		directory = path
		return err
	})
	if err != nil {
		return "", fmt.Errorf("query working directory of process %d: %w", p.pid, err)
	}
	return directory, nil
}

// Environment returns the environment variables of the process, each in the
// form "NAME=value".
func (p *Process) Environment() ([]string, error) {
	var variables []string
	err := p.readProcess(func(memory *processMemory) error {
		block, err := memory.environmentBlock()
		if err != nil {
			return err
		}
		variables = parseEnvironmentBlock(block)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("query environment of process %d: %w", p.pid, err)
	}
	return variables, nil
}

// readProcess opens the process for reading its memory, finds its process
// parameters and calls read with a processMemory for them.
func (p *Process) readProcess(read func(*processMemory) error) error {
	return p.withAccess(readAccess, func(handle windows.Handle) error {
		wow64, err := isWow64(handle)
		if err != nil {
			return err
		}
		var memory *processMemory
		if wow64 {
			memory, err = memory32(handle)
		} else {
			memory, err = memory64(handle)
		}
		if err != nil {
			return err
		}
		return read(memory)
	})
}

// processMemory reads the memory of another process in the width of its
// address space.
type processMemory struct {
	// read returns the size bytes that lie at address.
	read func(address uint64, size uint) ([]byte, error)
	// commandLine and currentDirectory are the strings that the process
	// parameters of the process record, and environment is the address of
	// its environment block.
	commandLine      remoteString
	currentDirectory remoteString
	environment      uint64
}

// remoteString is a UNICODE_STRING in another process.
type remoteString struct {
	// Address is the address of the string in the process.
	Address uint64
	// Length is the length of the string in bytes, not counting the
	// terminating null character.
	Length uint16
}

// text returns the string that s names, or the empty string when the
// process parameters record no string.
func (m *processMemory) text(s remoteString) (string, error) {
	if s.Address == 0 || s.Length == 0 {
		return "", nil
	}
	data, err := m.read(s.Address, uint(s.Length))
	if err != nil {
		return "", err
	}
	return decodeUTF16(data), nil
}

// environmentBlock reads the environment block of the process: UTF-16
// strings, each ending in a null character, that a further null character
// ends.
func (m *processMemory) environmentBlock() ([]byte, error) {
	const (
		// The environment block has no size that could be queried, so it
		// is read until its end shows. A read ends at a page boundary,
		// because a page behind the block can be absent from the process.
		pageSize = 4096
		maxSize  = 256 * 1024
	)
	if m.environment == 0 {
		return nil, nil
	}

	block := make([]byte, 0, pageSize)
	for len(block) < maxSize {
		address := m.environment + uint64(len(block))
		request := uint(pageSize - address%pageSize)
		if rest := uint(maxSize - len(block)); request > rest {
			request = rest
		}
		for request > 0 {
			chunk, err := m.read(address, request)
			block = append(block, chunk...)
			address += uint64(len(chunk))
			// The end can lie in two reads, so the block is searched whole.
			if end := environmentEnd(block); end >= 0 {
				return block[:end], nil
			}
			if err == nil {
				break
			}
			if len(chunk) > 0 {
				// The memory ends behind the bytes that came. The next
				// read asks for what the page still holds.
				request = uint(pageSize - address%pageSize)
				if rest := uint(maxSize - len(block)); request > rest {
					request = rest
				}
				continue
			}
			// The read stopped at the address itself, so a smaller one can
			// still reach the memory.
			if request == 1 {
				return nil, fmt.Errorf("read the environment at %#x: %w", address, err)
			}
			request /= 2
		}
		if request == 0 && len(block) == 0 {
			return nil, fmt.Errorf("read the environment at %#x: the read returned no byte", m.environment)
		}
	}
	return nil, fmt.Errorf("the environment has no end within %d bytes", maxSize)
}

// environmentEnd returns the length of the environment block in block,
// which is the position after the null character that ends its last string.
// It reports -1 when block holds no end of the block.
func environmentEnd(block []byte) int {
	for i := 0; i+3 < len(block); i += 2 {
		if block[i] == 0 && block[i+1] == 0 && block[i+2] == 0 && block[i+3] == 0 {
			return i + 2
		}
	}
	return -1
}

// parseEnvironmentBlock splits an environment block into its strings.
func parseEnvironmentBlock(block []byte) []string {
	var variables []string
	var units []uint16
	for i := 0; i+1 < len(block); i += 2 {
		unit := binary.LittleEndian.Uint16(block[i:])
		if unit == 0 {
			if len(units) == 0 {
				// The empty string ends the block.
				return variables
			}
			variables = append(variables, windows.UTF16ToString(units))
			units = nil
			continue
		}
		units = append(units, unit)
	}
	if len(units) > 0 {
		variables = append(variables, windows.UTF16ToString(units))
	}
	return variables
}

// decodeUTF16 converts a UTF-16 string from little-endian bytes, stopping at
// a null character.
func decodeUTF16(data []byte) string {
	units := make([]uint16, len(data)/2)
	for i := range units {
		units[i] = binary.LittleEndian.Uint16(data[2*i:])
	}
	return windows.UTF16ToString(units)
}

// readMemory32 returns the size bytes that lie at address in the 32-bit
// process that handle opens.
func readMemory32(handle windows.Handle, address uint32, size uint) ([]byte, error) {
	buffer := make([]byte, size)
	read, err := readInto32(handle, address, buffer)
	if read > len(buffer) {
		read = len(buffer)
	}
	if err == nil && read != len(buffer) {
		err = io.ErrUnexpectedEOF
	}
	return buffer[:read], err
}

// readMemory64 returns the size bytes that lie at address in the 64-bit
// process that handle opens.
func readMemory64(handle windows.Handle, address uint64, size uint) ([]byte, error) {
	buffer := make([]byte, size)
	read, err := readInto64(handle, address, buffer)
	if read > len(buffer) {
		read = len(buffer)
	}
	if err == nil && read != len(buffer) {
		err = io.ErrUnexpectedEOF
	}
	return buffer[:read], err
}

// memory32 returns a reader for the 32-bit process that handle opens.
func memory32(handle windows.Handle) (*processMemory, error) {
	peb, err := pebAddress32(handle)
	if err != nil {
		return nil, err
	}
	block, err := readMemory32(handle, uint32(peb), uint(unsafe.Sizeof(processEnvironmentBlock32{})))
	if err != nil {
		return nil, fmt.Errorf("read the process environment block at %#x: %w", peb, err)
	}
	parameters := (*processEnvironmentBlock32)(unsafe.Pointer(&block[0])).ProcessParameters
	if parameters == 0 {
		return nil, errors.New("the process has no process parameters")
	}
	data, err := readMemory32(handle, parameters, uint(unsafe.Sizeof(rtlUserProcessParameters32{})))
	if err != nil {
		return nil, fmt.Errorf("read the process parameters at %#x: %w", parameters, err)
	}
	raw := (*rtlUserProcessParameters32)(unsafe.Pointer(&data[0]))
	return &processMemory{
		read: func(address uint64, size uint) ([]byte, error) {
			return readMemory32(handle, uint32(address), size)
		},
		commandLine:      remoteString{Address: uint64(raw.CommandLineAddress), Length: raw.CommandLineLength},
		currentDirectory: remoteString{Address: uint64(raw.CurrentDirectoryPathAddress), Length: raw.CurrentDirectoryPathNameLength},
		environment:      uint64(raw.EnvironmentAddress),
	}, nil
}

// memory64 returns a reader for the 64-bit process that handle opens.
func memory64(handle windows.Handle) (*processMemory, error) {
	peb, err := pebAddress64(handle)
	if err != nil {
		return nil, err
	}
	block, err := readMemory64(handle, peb, uint(unsafe.Sizeof(processEnvironmentBlock64{})))
	if err != nil {
		return nil, fmt.Errorf("read the process environment block at %#x: %w", peb, err)
	}
	parameters := (*processEnvironmentBlock64)(unsafe.Pointer(&block[0])).ProcessParameters
	if parameters == 0 {
		return nil, errors.New("the process has no process parameters")
	}
	data, err := readMemory64(handle, parameters, uint(unsafe.Sizeof(rtlUserProcessParameters64{})))
	if err != nil {
		return nil, fmt.Errorf("read the process parameters at %#x: %w", parameters, err)
	}
	raw := (*rtlUserProcessParameters64)(unsafe.Pointer(&data[0]))
	return &processMemory{
		read: func(address uint64, size uint) ([]byte, error) {
			return readMemory64(handle, address, size)
		},
		commandLine:      remoteString{Address: raw.CommandLineAddress, Length: raw.CommandLineLength},
		currentDirectory: remoteString{Address: raw.CurrentDirectoryPathAddress, Length: raw.CurrentDirectoryPathNameLength},
		environment:      raw.EnvironmentAddress,
	}, nil
}
