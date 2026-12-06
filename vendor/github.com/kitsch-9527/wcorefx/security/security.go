//go:build windows

// Package security inspects and adjusts the Windows security state of the
// running process: token privileges and groups, elevation, domain membership
// and the authenticode signatures of files.
//
// Functions take a token or process handle from golang.org/x/sys/windows and
// return plain Go values.
package security

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"unsafe"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
	"golang.org/x/sys/windows"
)

// PrivilegeAttributes is a set of SE_PRIVILEGE_* flags that describe how a
// privilege is held in a token.
type PrivilegeAttributes uint32

const (
	PrivilegeEnabledByDefault PrivilegeAttributes = windows.SE_PRIVILEGE_ENABLED_BY_DEFAULT
	PrivilegeEnabled          PrivilegeAttributes = windows.SE_PRIVILEGE_ENABLED
	PrivilegeRemoved          PrivilegeAttributes = windows.SE_PRIVILEGE_REMOVED
	PrivilegeUsedForAccess    PrivilegeAttributes = windows.SE_PRIVILEGE_USED_FOR_ACCESS
)

var privilegeAttributeNames = []flagName[PrivilegeAttributes]{
	{PrivilegeEnabledByDefault, "EnabledByDefault"},
	{PrivilegeEnabled, "Enabled"},
	{PrivilegeRemoved, "Removed"},
	{PrivilegeUsedForAccess, "UsedForAccess"},
}

// IsEnabledByDefault reports whether the privilege was enabled when the token
// was created.
func (a PrivilegeAttributes) IsEnabledByDefault() bool { return a&PrivilegeEnabledByDefault != 0 }

// IsEnabled reports whether the privilege is enabled.
func (a PrivilegeAttributes) IsEnabled() bool { return a&PrivilegeEnabled != 0 }

// IsRemoved reports whether the privilege has been removed from the token.
func (a PrivilegeAttributes) IsRemoved() bool { return a&PrivilegeRemoved != 0 }

// IsUsedForAccess reports whether the privilege was used to gain access.
func (a PrivilegeAttributes) IsUsedForAccess() bool { return a&PrivilegeUsedForAccess != 0 }

// String returns the names of the set flags joined with "|", "Disabled" when
// no flag is set, or the value in hexadecimal when it has unknown bits.
func (a PrivilegeAttributes) String() string {
	if a == 0 {
		return "Disabled"
	}
	return flagsString(a, privilegeAttributeNames)
}

// SIDAttributes is a set of SE_GROUP_* flags that describe how a SID is held
// in a token.
type SIDAttributes uint32

const (
	SIDMandatory        SIDAttributes = windows.SE_GROUP_MANDATORY
	SIDEnabledByDefault SIDAttributes = windows.SE_GROUP_ENABLED_BY_DEFAULT
	SIDEnabled          SIDAttributes = windows.SE_GROUP_ENABLED
	SIDOwner            SIDAttributes = windows.SE_GROUP_OWNER
	SIDUseForDenyOnly   SIDAttributes = windows.SE_GROUP_USE_FOR_DENY_ONLY
	SIDIntegrityEnabled SIDAttributes = windows.SE_GROUP_INTEGRITY_ENABLED
	SIDLogonID          SIDAttributes = windows.SE_GROUP_LOGON_ID
	SIDResource         SIDAttributes = windows.SE_GROUP_RESOURCE
)

var sidAttributeNames = []flagName[SIDAttributes]{
	{SIDMandatory, "Mandatory"},
	{SIDEnabledByDefault, "EnabledByDefault"},
	{SIDEnabled, "Enabled"},
	{SIDOwner, "Owner"},
	{SIDUseForDenyOnly, "UseForDenyOnly"},
	{SIDIntegrityEnabled, "IntegrityEnabled"},
	{SIDLogonID, "LogonID"},
	{SIDResource, "Resource"},
}

// IsEnabledByDefault reports whether the SID was enabled when the token was
// created.
func (a SIDAttributes) IsEnabledByDefault() bool { return a&SIDEnabledByDefault != 0 }

// IsEnabled reports whether the SID is enabled in the token.
func (a SIDAttributes) IsEnabled() bool { return a&SIDEnabled != 0 }

// IsDenyOnly reports whether the token holds the SID for denying access only,
// as it does for the Administrators group of a filtered token.
func (a SIDAttributes) IsDenyOnly() bool { return a&SIDUseForDenyOnly != 0 }

// IsOwner reports whether the SID can be the owner of objects the token
// creates.
func (a SIDAttributes) IsOwner() bool { return a&SIDOwner != 0 }

// IsLogonID reports whether the SID identifies the logon session of the token.
func (a SIDAttributes) IsLogonID() bool { return a&SIDLogonID == SIDLogonID }

// String returns the names of the set flags joined with "|", "0" when no flag
// is set, or the value in hexadecimal when it has unknown bits.
func (a SIDAttributes) String() string {
	return flagsString(a, sidAttributeNames)
}

// flagName pairs a flag with the name that flagsString reports for it.
type flagName[T ~uint32] struct {
	flag T
	name string
}

// flagsString renders the flags that are set in value. A value with bits
// outside the known flags is rendered in hexadecimal instead of by name.
func flagsString[T ~uint32](value T, names []flagName[T]) string {
	var known T
	for _, n := range names {
		known |= n.flag
	}
	if value&^known != 0 {
		// The value formats its number, not itself: fmt calls String for
		// the hexadecimal verb too, which would call this function again.
		return fmt.Sprintf("%T(%#x)", value, uint32(value))
	}
	var set []string
	for _, n := range names {
		if value&n.flag != 0 {
			set = append(set, n.name)
		}
	}
	if len(set) == 0 {
		return "0"
	}
	return strings.Join(set, "|")
}

// Account is a SID resolved to the domain and the user or group it names.
type Account struct {
	// Domain is the domain or computer the account belongs to. It is empty
	// for accounts without one.
	Domain string
	// Name is the user or group name.
	Name string
}

// SIDAccount is a SID together with the account it names and the attributes
// it carries in a token.
type SIDAccount struct {
	// SID is the string form of the SID, such as "S-1-5-32-544".
	SID string
	// Account is the account that the SID names. Name is the string form
	// of the SID when it does not resolve to an account.
	Account
	// Attributes describe how the token holds the SID.
	Attributes SIDAttributes
}

// Privilege is a privilege held by a token.
type Privilege struct {
	// Name is the system-defined name of the privilege, such as
	// "SeDebugPrivilege".
	Name string
	// Attributes describe how the token holds the privilege.
	Attributes PrivilegeAttributes
}

// LookupAccount resolves sid to its domain and account name.
func LookupAccount(sid *windows.SID) (Account, error) {
	domain, name, err := winapi.LookupSIDAccount(sid)
	if err != nil {
		return Account{}, fmt.Errorf("lookup account for SID %s: %w", sid, err)
	}
	return Account{Domain: domain, Name: name}, nil
}

// TokenUser returns the account that token belongs to.
func TokenUser(token windows.Token) (Account, error) {
	user, err := token.GetTokenUser()
	if err != nil {
		return Account{}, fmt.Errorf("query token user: %w", err)
	}
	return LookupAccount(user.User.Sid)
}

// IsAdmin reports whether the effective token of the calling thread holds
// membership in the built-in Administrators group. For a process that runs
// with a filtered token under User Account Control it reports false.
func IsAdmin() (bool, error) {
	administrators, err := builtinAdministrators()
	if err != nil {
		return false, err
	}
	defer windows.FreeSid(administrators)

	// A zero token handle makes CheckTokenMembership test the impersonation
	// token of the thread, or the process token when it does not
	// impersonate.
	admin, err := windows.Token(0).IsMember(administrators)
	if err != nil {
		return false, fmt.Errorf("check Administrators membership: %w", err)
	}
	return admin, nil
}

// builtinAdministrators returns the SID of the built-in Administrators group.
func builtinAdministrators() (*windows.SID, error) {
	var sid *windows.SID
	authority := windows.SECURITY_NT_AUTHORITY
	err := windows.AllocateAndInitializeSid(&authority, 2,
		windows.SECURITY_BUILTIN_DOMAIN_RID, windows.DOMAIN_ALIAS_RID_ADMINS,
		0, 0, 0, 0, 0, 0, &sid)
	if err != nil {
		return nil, fmt.Errorf("allocate Administrators SID: %w", err)
	}
	return sid, nil
}

// IsElevated reports whether token is elevated, which Windows records in the
// TokenElevation attribute. Windows versions before Vista do not have that
// attribute, so the call fails there and IsAdmin is the applicable test.
func IsElevated(token windows.Token) (bool, error) {
	var elevated, returned uint32
	err := windows.GetTokenInformation(
		token,
		windows.TokenElevation,
		(*byte)(unsafe.Pointer(&elevated)),
		uint32(unsafe.Sizeof(elevated)),
		&returned,
	)
	if err != nil {
		return false, fmt.Errorf("query token elevation: %w", err)
	}
	return elevated != 0, nil
}

// IsProcessElevated reports whether the primary token of the process proc is
// elevated. proc must hold PROCESS_QUERY_LIMITED_INFORMATION or
// PROCESS_QUERY_INFORMATION.
func IsProcessElevated(proc windows.Handle) (bool, error) {
	token, err := openProcessToken(proc)
	if err != nil {
		return false, err
	}
	defer token.Close()
	return IsElevated(token)
}

// TokenPrivileges returns the privileges held by token.
func TokenPrivileges(token windows.Token) ([]Privilege, error) {
	info, buffer, err := queryGroupsAndPrivileges(token)
	if err != nil {
		return nil, err
	}
	defer runtime.KeepAlive(buffer)
	entries := unsafe.Slice(info.Privileges, info.PrivilegeCount)
	privileges := make([]Privilege, len(entries))
	for i, entry := range entries {
		name, err := PrivilegeName(entry.Luid)
		if err != nil {
			return nil, fmt.Errorf("resolve privilege %d: %w", i, err)
		}
		privileges[i] = Privilege{Name: name, Attributes: PrivilegeAttributes(entry.Attributes)}
	}
	return privileges, nil
}

// ProcessPrivileges returns the privileges held by the primary token of the
// process proc.
func ProcessPrivileges(proc windows.Handle) ([]Privilege, error) {
	token, err := openProcessToken(proc)
	if err != nil {
		return nil, err
	}
	defer token.Close()
	return TokenPrivileges(token)
}

// TokenGroups returns the groups and logon sessions held by token as resolved
// accounts. SIDs that no longer resolve to an account are named by their
// string form. SIDs of a restricted token are not included.
func TokenGroups(token windows.Token) ([]SIDAccount, error) {
	info, buffer, err := queryGroupsAndPrivileges(token)
	if err != nil {
		return nil, err
	}
	defer runtime.KeepAlive(buffer)
	return lookupSIDAccounts(unsafe.Slice(info.Sids, info.SidCount)), nil
}

// lookupSIDAccounts resolves the accounts of sids. A SID that cannot be
// resolved is represented by its string form rather than failing the list.
func lookupSIDAccounts(sids []windows.SIDAndAttributes) []SIDAccount {
	accounts := make([]SIDAccount, len(sids))
	for i, entry := range sids {
		account, err := LookupAccount(entry.Sid)
		if err != nil {
			account = Account{Name: entry.Sid.String()}
		}
		accounts[i] = SIDAccount{
			SID:        entry.Sid.String(),
			Account:    account,
			Attributes: SIDAttributes(entry.Attributes),
		}
	}
	return accounts
}

// openProcessToken opens the primary token of the process proc for query.
func openProcessToken(proc windows.Handle) (windows.Token, error) {
	var token windows.Token
	err := windows.OpenProcessToken(proc, windows.TOKEN_QUERY, &token)
	if err != nil {
		return 0, fmt.Errorf("open process token: %w", err)
	}
	return token, nil
}

// queryGroupsAndPrivileges queries the TOKEN_GROUPS_AND_PRIVILEGES class of
// token. The pointers in the result refer into the returned buffer.
func queryGroupsAndPrivileges(token windows.Token) (*tokenGroupsAndPrivileges, []byte, error) {
	buffer, err := tokenInformation(token, windows.TokenGroupsAndPrivileges)
	if err != nil {
		return nil, nil, err
	}
	if len(buffer) < int(unsafe.Sizeof(tokenGroupsAndPrivileges{})) {
		return nil, nil, fmt.Errorf("query token information: %d bytes, want at least %d", len(buffer), unsafe.Sizeof(tokenGroupsAndPrivileges{}))
	}
	return (*tokenGroupsAndPrivileges)(unsafe.Pointer(&buffer[0])), buffer, nil
}

// tokenGroupsAndPrivileges mirrors the Win32 TOKEN_GROUPS_AND_PRIVILEGES
// structure. Its pointers are only valid inside the buffer that
// tokenGroupsAndPrivileges returns.
type tokenGroupsAndPrivileges struct {
	SidCount            uint32
	SidLength           uint32
	Sids                *windows.SIDAndAttributes
	RestrictedSidCount  uint32
	RestrictedSidLength uint32
	RestrictedSids      *windows.SIDAndAttributes
	PrivilegeCount      uint32
	PrivilegeLength     uint32
	Privileges          *windows.LUIDAndAttributes
	AuthenticationID    windows.LUID
}

// tokenInformation returns the raw token information of the given class.
func tokenInformation(token windows.Token, class uint32) ([]byte, error) {
	// The information can grow between the size query and the fetch, so a
	// fetch that reports an insufficient buffer is retried a bounded number
	// of times.
	const attempts = 3
	for i := 0; i < attempts; i++ {
		buffer, err := queryTokenInformation(token, class)
		if err == nil {
			return buffer, nil
		}
		if !errors.Is(err, windows.ERROR_INSUFFICIENT_BUFFER) || i == attempts-1 {
			return nil, err
		}
	}
	panic("unreachable")
}

// queryTokenInformation fetches the token information of class once.
func queryTokenInformation(token windows.Token, class uint32) ([]byte, error) {
	var size uint32
	err := windows.GetTokenInformation(token, class, nil, 0, &size)
	if !errors.Is(err, windows.ERROR_INSUFFICIENT_BUFFER) {
		return nil, fmt.Errorf("query token information size: %w", err)
	}
	if size == 0 {
		return []byte{}, nil
	}
	buffer := make([]byte, size)
	err = windows.GetTokenInformation(token, class, &buffer[0], size, &size)
	if err != nil {
		return nil, fmt.Errorf("query token information: %w", err)
	}
	return buffer, nil
}
