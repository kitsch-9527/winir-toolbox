//go:build windows

package process

import (
	"errors"
	"fmt"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Module is the executable or a library that a process has loaded.
type Module struct {
	// Base is the address at which the module is loaded in the process.
	Base uint64
	// Size is the size of the image of the module in bytes.
	Size uint32
	// Path is the path of the file of the module.
	Path string
	// Name is the file name of the module, such as "ntdll.dll".
	Name string
}

// Modules returns the modules that the process has loaded, the executable
// first. A module that ends while the modules are listed is left out.
func (p *Process) Modules() ([]Module, error) {
	var modules []Module
	err := p.withAccess(readAccess, func(handle windows.Handle) error {
		var err error
		modules, err = modulesOf(handle)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("query modules of process %d: %w", p.pid, err)
	}
	return modules, nil
}

// modulesOf lists the modules of the process that handle opens.
func modulesOf(handle windows.Handle) ([]Module, error) {
	modules, err := modulesByEnumeration(handle)
	if err == nil {
		return modules, nil
	}
	// A 32-bit process cannot enumerate the modules of a 64-bit process.
	// There the loader list in the process environment block leads to them.
	if modules, walkErr := modules64(handle); walkErr == nil {
		return modules, nil
	}
	return nil, err
}

// modulesByEnumeration lists the modules of the process that handle opens
// through EnumProcessModulesEx.
func modulesByEnumeration(handle windows.Handle) ([]Module, error) {
	const attempts = 3
	for i := 0; i < attempts; i++ {
		// The first call asks for the size of the list of module handles.
		var size uint32
		err := windows.EnumProcessModulesEx(handle, nil, 0, &size, windows.LIST_MODULES_ALL)
		if err != nil && !errors.Is(err, windows.ERROR_INSUFFICIENT_BUFFER) {
			return nil, err
		}
		if size == 0 {
			return nil, nil
		}
		modules := make([]windows.Handle, size/uint32(unsafe.Sizeof(windows.Handle(0))))
		err = windows.EnumProcessModulesEx(handle, &modules[0], size, &size, windows.LIST_MODULES_ALL)
		if err == nil {
			return moduleInfos(handle, modules)
		}
		// A module that was loaded between the two calls makes the list
		// too small.
		if !errors.Is(err, windows.ERROR_INSUFFICIENT_BUFFER) || i == attempts-1 {
			return nil, err
		}
	}
	panic("unreachable")
}

// moduleInfos describes the modules that handles list in the process that
// handle opens.
func moduleInfos(handle windows.Handle, handles []windows.Handle) ([]Module, error) {
	// The buffer is larger than MAX_PATH so that a long path is not cut
	// off.
	buffer := make([]uint16, 4*windows.MAX_PATH)
	modules := make([]Module, 0, len(handles))
	for _, module := range handles {
		if err := windows.GetModuleFileNameEx(handle, module, &buffer[0], uint32(len(buffer))); err != nil {
			continue
		}
		path := windows.UTF16ToString(buffer)
		var info windows.ModuleInfo
		if err := windows.GetModuleInformation(handle, module, &info, uint32(unsafe.Sizeof(info))); err != nil {
			info.SizeOfImage = 0
		}
		modules = append(modules, Module{
			Base: uint64(module),
			Size: info.SizeOfImage,
			Path: path,
			Name: filepath.Base(path),
		})
	}
	return modules, nil
}
