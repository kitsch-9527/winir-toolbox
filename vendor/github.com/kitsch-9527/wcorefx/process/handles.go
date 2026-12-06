//go:build windows

package process

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unsafe"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
	"golang.org/x/sys/windows"
)

// Handle is a handle that a process has open.
type Handle struct {
	// Value is the value of the handle in the process.
	Value uint64
	// Type is the name of the type of the object that the handle refers
	// to, such as "File" or "Process". It is empty for a handle that the
	// calling process cannot duplicate or whose type Windows does not
	// report in time.
	Type string
	// Access is the mask of the access rights that the handle grants.
	Access uint32
}

// Handles returns the handles that the process has open.
func (p *Process) Handles() ([]Handle, error) {
	var handles []Handle
	err := p.withAccess(windows.PROCESS_DUP_HANDLE, func(source windows.Handle) error {
		entries, err := handleEntries()
		if err != nil {
			return err
		}

		handles = make([]Handle, 0)
		for _, entry := range entries {
			if entry.UniqueProcessID != uintptr(p.pid) {
				continue
			}
			handle := Handle{Value: uint64(entry.HandleValue), Access: entry.GrantedAccess}
			if duplicate, err := duplicateHandle(source, entry.HandleValue); err == nil {
				var queryErr error
				handle.Type, queryErr = objectTypeName(duplicate)
				if !errors.Is(queryErr, errStuckHandle) {
					windows.CloseHandle(duplicate)
				}
			}
			handles = append(handles, handle)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("query handles of process %d: %w", p.pid, err)
	}
	return handles, nil
}

// handleEntries returns the handles that every process of the system has
// open.
func handleEntries() ([]systemHandleTableEntryInfoEx, error) {
	buffer, err := querySystemInformation(windows.SystemExtendedHandleInformation, 1024*1024)
	if err != nil {
		return nil, err
	}
	header := (*systemHandleInformationEx)(unsafe.Pointer(&buffer[0]))
	entrySize := unsafe.Sizeof(systemHandleTableEntryInfoEx{})
	first := unsafe.Offsetof(systemHandleInformationEx{}.Handles)
	if first+header.NumberOfHandles*entrySize > uintptr(len(buffer)) {
		return nil, fmt.Errorf("the kernel reports %d handles in %d bytes", header.NumberOfHandles, len(buffer))
	}
	return unsafe.Slice(&header.Handles[0], header.NumberOfHandles), nil
}

// duplicateHandle copies the handle with the value value that the process
// behind source holds into the calling process, with the same access rights.
// The caller closes the copy.
func duplicateHandle(source windows.Handle, value uintptr) (windows.Handle, error) {
	var duplicate windows.Handle
	err := windows.DuplicateHandle(
		source,
		windows.Handle(value),
		windows.CurrentProcess(),
		&duplicate,
		0,
		false,
		windows.DUPLICATE_SAME_ACCESS,
	)
	if err != nil {
		return 0, err
	}
	return duplicate, nil
}

// errStuckHandle is the error of a query of a handle that does not answer.
var errStuckHandle = errors.New("Windows does not answer the query of the handle")

// objectTypeQueryTimeout bounds the wait for the type of one handle.
const objectTypeQueryTimeout = 100 * time.Millisecond

// typeNameAnswer carries the answer of a type query across a goroutine.
type typeNameAnswer struct {
	name string
	err  error
}

// objectTypeName returns the name of the type of the object that handle
// refers to.
//
// The query blocks on a handle on which an operation waits, a pipe with a
// read pending for example, until that operation ends. So the query runs in
// another goroutine and gives up after objectTypeQueryTimeout. A handle
// whose query is still running then stays open, because closing a handle
// while a query waits on it makes some versions of Windows stop with a bug
// check. errStuckHandle reports the case.
func objectTypeName(handle windows.Handle) (string, error) {
	answer := make(chan typeNameAnswer, 1)
	go func() {
		name, err := queryObjectTypeName(handle)
		answer <- typeNameAnswer{name: name, err: err}
	}()

	timer := time.NewTimer(objectTypeQueryTimeout)
	defer timer.Stop()
	select {
	case a := <-answer:
		return a.name, a.err
	case <-timer.C:
		return "", errStuckHandle
	}
}

// queryObjectTypeName asks Windows for the type of the object that handle
// refers to.
func queryObjectTypeName(handle windows.Handle) (string, error) {
	buffer := make([]byte, 256)
	for attempt := 0; attempt < 2; attempt++ {
		var returned uint32
		err := winapi.NtQueryObject(handle, objectTypeInformation, unsafe.Pointer(&buffer[0]), uint32(len(buffer)), &returned)
		if err == nil {
			// The name lies behind the UNICODE_STRING that starts
			// the buffer.
			return (*winapi.UnicodeString)(unsafe.Pointer(&buffer[0])).StringIn(buffer), nil
		}
		if !errors.Is(err, windows.STATUS_BUFFER_TOO_SMALL) && !errors.Is(err, windows.STATUS_INFO_LENGTH_MISMATCH) {
			return "", err
		}
		// The reported length leaves out the terminating null character.
		buffer = make([]byte, returned+2)
	}
	return "", fmt.Errorf("the type name does not fit into %d bytes", len(buffer))
}

// OpenFile is a file on a disk volume that a process has open.
type OpenFile struct {
	// Path is the path of the file.
	Path string
	// Handle is the value of the handle in the process.
	Handle uint64
}

// OpenFiles returns the files on disk volumes that the process has open. A
// file that the calling process cannot duplicate the handle of, or for which
// Windows does not report a path, is left out.
func (p *Process) OpenFiles() ([]OpenFile, error) {
	var files []OpenFile
	err := p.withAccess(windows.PROCESS_DUP_HANDLE, func(source windows.Handle) error {
		entries, err := handleEntries()
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if entry.UniqueProcessID != uintptr(p.pid) {
				continue
			}
			duplicate, err := duplicateHandle(source, entry.HandleValue)
			if err != nil {
				continue
			}
			path, isFile := diskFilePath(duplicate)
			windows.CloseHandle(duplicate)
			if isFile {
				files = append(files, OpenFile{Path: path, Handle: uint64(entry.HandleValue)})
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("query open files of process %d: %w", p.pid, err)
	}
	return files, nil
}

// diskFilePath reports whether handle refers to a file on a disk volume and
// returns the path of the file in that case.
func diskFilePath(handle windows.Handle) (string, bool) {
	kind, _ := windows.GetFileType(handle)
	if kind != fileTypeDisk {
		return "", false
	}
	path, err := finalPathName(handle)
	if err != nil {
		return "", false
	}
	return path, true
}

// finalPathName returns the path with a drive letter of the file that handle
// refers to, as GetFinalPathNameByHandle reports it.
func finalPathName(handle windows.Handle) (string, error) {
	buffer := make([]uint16, windows.MAX_PATH+1)
	for attempt := 0; attempt < 2; attempt++ {
		length, err := windows.GetFinalPathNameByHandle(handle, &buffer[0], uint32(len(buffer)), volumeNameDos)
		if err != nil {
			return "", err
		}
		// A length that equals the size of the buffer means that the
		// path does not fit and that length is the size it needs.
		if int(length) < len(buffer) {
			return stripPathPrefix(windows.UTF16ToString(buffer[:length])), nil
		}
		buffer = make([]uint16, length+1)
	}
	return "", fmt.Errorf("the path does not fit into %d characters", len(buffer))
}

// fileIdentity names the file that a handle refers to: the volume that holds
// it and the index that Windows gave it there. Two handles to one file have
// the same identity, whichever name the caller used to open it.
type fileIdentity struct {
	volume uint32
	index  uint64
}

// identityOf returns the identity of the file that handle refers to.
func identityOf(handle windows.Handle) (fileIdentity, error) {
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(handle, &info); err != nil {
		return fileIdentity{}, err
	}
	return fileIdentity{
		volume: info.VolumeSerialNumber,
		index:  uint64(info.FileIndexHigh)<<32 | uint64(info.FileIndexLow),
	}, nil
}

// identityOfPath returns the identity of the file or directory at path. It
// asks for no access to the content, which also opens a file that another
// process keeps to itself.
func identityOfPath(path string) (fileIdentity, error) {
	file, err := openForQuery(path)
	if err != nil {
		return fileIdentity{}, err
	}
	defer windows.CloseHandle(file)
	return identityOf(file)
}

// openForQuery opens the file or the directory at path in order to ask
// Windows about it. It asks for no access to the content, which also opens a
// file that another process keeps to itself.
func openForQuery(path string) (windows.Handle, error) {
	pathPtr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	file, err := windows.CreateFile(
		pathPtr,
		0,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil,
		windows.OPEN_EXISTING,
		// The flag also opens a directory.
		windows.FILE_FLAG_BACKUP_SEMANTICS,
		0,
	)
	if err != nil {
		return 0, fmt.Errorf("open %s: %w", path, err)
	}
	return file, nil
}

// stripPathPrefix removes the prefix that turns a path into one that needs
// no interpretation of names such as "..", which Windows puts before the
// paths that it reports.
func stripPathPrefix(path string) string {
	if rest, ok := strings.CutPrefix(path, `\\?\UNC\`); ok && rest != "" {
		return `\\` + rest
	}
	if rest, ok := strings.CutPrefix(path, `\\?\`); ok && rest != "" {
		return rest
	}
	return path
}
