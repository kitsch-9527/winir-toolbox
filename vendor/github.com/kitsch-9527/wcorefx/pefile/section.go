package pefile

import "fmt"

// Section is a section of a PE file.
type Section struct {
	// Name is the name of the section, such as ".text".
	Name string
	// VirtualAddress is the address at which the section is mapped, and
	// VirtualSize is its size in memory.
	VirtualAddress uint32
	VirtualSize    uint32
	// Size is the size of the section in the file, and Offset the position
	// at which it starts there.
	Size   uint32
	Offset uint32
}

// String returns the name and the addresses of the section.
func (s Section) String() string {
	return fmt.Sprintf("%s VA=%#x VSize=%d Size=%d Offset=%#x", s.Name, s.VirtualAddress, s.VirtualSize, s.Size, s.Offset)
}
