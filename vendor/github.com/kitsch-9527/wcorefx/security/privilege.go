//go:build windows

package security

import (
	"errors"
	"fmt"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
	"golang.org/x/sys/windows"
)

// ErrPrivilegeNotHeld is returned by EnablePrivilege and DisablePrivilege
// when the token of the process does not hold the named privilege.
var ErrPrivilegeNotHeld = errors.New("privilege not held by token")

// seDebugPrivilege names the privilege that grants access to the memory of
// other processes.
const seDebugPrivilege = "SeDebugPrivilege"

// EnablePrivilege enables the privilege name, such as "SeDebugPrivilege", in
// the token of the current process. It reports an error wrapping
// ErrPrivilegeNotHeld when the token does not hold the privilege.
func EnablePrivilege(name string) error {
	return adjustPrivilege(name, windows.SE_PRIVILEGE_ENABLED)
}

// DisablePrivilege disables the privilege name in the token of the current
// process. The privilege stays in the token and can be enabled again. It
// reports an error wrapping ErrPrivilegeNotHeld when the token does not hold
// the privilege.
func DisablePrivilege(name string) error {
	// SE_PRIVILEGE_DISABLED is zero: the privilege keeps no attribute.
	return adjustPrivilege(name, 0)
}

// EnableDebugPrivilege enables SeDebugPrivilege in the token of the current
// process. It reports an error wrapping ErrPrivilegeNotHeld when the token
// does not hold the privilege, which is the case for processes that do not
// run with administrator rights.
func EnableDebugPrivilege() error {
	return EnablePrivilege(seDebugPrivilege)
}

// DisableDebugPrivilege disables SeDebugPrivilege in the token of the current
// process.
func DisableDebugPrivilege() error {
	return DisablePrivilege(seDebugPrivilege)
}

// PrivilegeName resolves luid to the system-defined name of the privilege,
// such as "SeDebugPrivilege".
func PrivilegeName(luid windows.LUID) (string, error) {
	var size uint32
	err := lookupPrivilegeName(nil, &luid, nil, &size)
	if !errors.Is(err, windows.ERROR_INSUFFICIENT_BUFFER) {
		return "", fmt.Errorf("query privilege name size: %w", err)
	}
	if size == 0 {
		return "", fmt.Errorf("query privilege name size: no name for LUID %v", luid)
	}
	name := make([]uint16, size)
	if err := lookupPrivilegeName(nil, &luid, &name[0], &size); err != nil {
		return "", fmt.Errorf("query privilege name: %w", err)
	}
	return windows.UTF16ToString(name), nil
}

// adjustPrivilege sets the attributes of the privilege name in the token of
// the current process to attributes and verifies the new state.
func adjustPrivilege(name string, attributes uint32) error {
	var token windows.Token
	err := windows.OpenProcessToken(
		windows.CurrentProcess(),
		windows.TOKEN_ADJUST_PRIVILEGES|windows.TOKEN_QUERY,
		&token,
	)
	if err != nil {
		return fmt.Errorf("open process token: %w", err)
	}
	defer token.Close()

	namePtr, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return fmt.Errorf("encode privilege name: %w", err)
	}
	var luid windows.LUID
	if err := windows.LookupPrivilegeValue(nil, namePtr, &luid); err != nil {
		return fmt.Errorf("lookup privilege %q: %w", name, err)
	}

	state := windows.Tokenprivileges{
		PrivilegeCount: 1,
		Privileges: [1]windows.LUIDAndAttributes{
			{Luid: luid, Attributes: attributes},
		},
	}
	// AdjustTokenPrivileges reports success even when the privilege is not
	// held by the token, so the result is verified by reading the state back.
	if err := windows.AdjustTokenPrivileges(token, false, &state, 0, nil, nil); err != nil {
		return fmt.Errorf("adjust privilege %q: %w", name, err)
	}
	return verifyPrivilegeState(token, name, attributes&windows.SE_PRIVILEGE_ENABLED != 0)
}

// verifyPrivilegeState reports whether privilege name is held by token with
// the enabled state enabled.
func verifyPrivilegeState(token windows.Token, name string, enabled bool) error {
	privileges, err := TokenPrivileges(token)
	if err != nil {
		return fmt.Errorf("verify privilege %q: %w", name, err)
	}
	for _, privilege := range privileges {
		if privilege.Name != name {
			continue
		}
		if privilege.Attributes.IsEnabled() == enabled {
			return nil
		}
		return fmt.Errorf("set privilege %q: state not accepted", name)
	}
	return fmt.Errorf("set privilege %q: %w", name, ErrPrivilegeNotHeld)
}

// lookupPrivilegeName calls LookupPrivilegeNameW, resolving the privilege luid
// of the system systemName into name. size is the capacity of name in UTF-16
// units on input and the required size on output.
func lookupPrivilegeName(systemName *uint16, luid *windows.LUID, name *uint16, size *uint32) error {
	_, err := winapi.LookupPrivilegeName(systemName, luid, name, size)
	return err
}
