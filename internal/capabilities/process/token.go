package process

import (
	"fmt"
	"unsafe"

	sec "github.com/kitsch-9527/wcorefx/security"
	coreps "github.com/kitsch-9527/winir-toolbox/internal/process"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
	"golang.org/x/sys/windows"
)

// ProcessToken 是 process_token builtin：pid 必填，返回
// dict{pid, user_name, user_sid, is_elevated, integrity_level, privileges?, err?}。
// 错误记入 err 字段（旧语义：不硬错误）。UnpackArgs 错误自带
// process_token: 前缀。
func ProcessToken(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var pid uint32
	if err := starlark.UnpackArgs("process_token", args, kwargs, "pid", &pid); err != nil {
		return nil, err
	}
	info := collectToken(coreps.NewProcessCache(), pid)
	return starlarkrt.MarshalValue(info), nil
}

// collectToken 是 process.token 的 Collect 逻辑体（cache.Get +
// PID 回绕校验 + OpenProcessToken + 用户/提权/完整性/权限）。
func collectToken(cache *coreps.ProcessCache, pid uint32) coreps.ProcessTokenInfo {
	cp := cache.Get(pid)
	if cp == nil || cp.Basic == nil {
		return coreps.ProcessTokenInfo{Pid: pid, Err: "process not found"}
	}
	if !cache.CheckPidReuse(pid, cp.Basic.CreateTimeRaw) {
		return coreps.ProcessTokenInfo{Pid: pid, Err: "PID reused or process exited"}
	}

	info := coreps.ProcessTokenInfo{Pid: pid}

	// OpenProcess + OpenProcessToken
	token, err := openProcessToken(pid)
	if err != nil {
		info.Err = fmt.Sprintf("OpenProcessToken: %v", err)
		return info
	}
	defer token.Close()

	// TokenUser → UserName + UserSID。SID 是稳定的证据标识：即使账户名解析失败
	// （域控不可达 / 账户已删除）也必须保留。
	userName, userSID, _ := getTokenUser(token)
	info.UserName = userName
	info.UserSID = userSID

	// TokenElevation via security package
	if h, err := windows.OpenProcess(windows.PROCESS_QUERY_INFORMATION, false, pid); err == nil {
		if elevated, err := sec.IsProcessElevated(h); err == nil {
			info.IsElevated = elevated
		}
		windows.CloseHandle(h)
	}

	// TokenIntegrityLevel
	info.IntegrityLevel = getTokenIntegrityLevel(token)

	// TokenPrivileges
	info.Privileges = getTokenPrivileges(token)

	return info
}

// ── internal helpers ────────────────────────────────────────────────────────

// openProcessToken opens the process and its token.
func openProcessToken(pid uint32) (windows.Token, error) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_INFORMATION, false, pid)
	if err != nil {
		return 0, fmt.Errorf("OpenProcess: %w", err)
	}
	defer windows.CloseHandle(h)

	var token windows.Token
	err = windows.OpenProcessToken(h, windows.TOKEN_QUERY, &token)
	if err != nil {
		return 0, fmt.Errorf("OpenProcessToken: %w", err)
	}
	return token, nil
}

// getTokenUser extracts the user name and SID string from a token.
func getTokenUser(token windows.Token) (string, string, error) {
	var size uint32
	err := windows.GetTokenInformation(token, windows.TokenUser, nil, 0, &size)
	if err != nil {
		// ERROR_INSUFFICIENT_BUFFER is expected when querying size
		if err != windows.ERROR_INSUFFICIENT_BUFFER {
			return "", "", fmt.Errorf("GetTokenInformation size query: %w", err)
		}
	}
	if size == 0 {
		return "", "", fmt.Errorf("GetTokenInformation returned 0 size")
	}
	buf := make([]byte, size)
	err = windows.GetTokenInformation(token, windows.TokenUser, &buf[0], size, &size)
	if err != nil {
		return "", "", fmt.Errorf("GetTokenInformation: %w", err)
	}
	tu := (*windows.Tokenuser)(unsafe.Pointer(&buf[0]))
	if tu.User.Sid == nil {
		return "", "", fmt.Errorf("TokenUser SID is nil")
	}
	sidStr := tu.User.Sid.String()
	account, domain, _, err := tu.User.Sid.LookupAccount("")
	if err != nil {
		// SID 仍有效（账户名解析失败常见于删除的账户或离线的域控）。
		return "", sidStr, fmt.Errorf("LookupAccount: %w", err)
	}
	return domain + "\\" + account, sidStr, nil
}

// getTokenIntegrityLevel retrieves the integrity level string from a token.
// Returns "Unknown" on failure (never errors).
func getTokenIntegrityLevel(token windows.Token) string {
	var size uint32
	err := windows.GetTokenInformation(token, windows.TokenIntegrityLevel, nil, 0, &size)
	if err != nil {
		// ERROR_INSUFFICIENT_BUFFER is expected when querying size
		if err != windows.ERROR_INSUFFICIENT_BUFFER {
			return "Unknown"
		}
	}
	if size == 0 {
		return "Unknown"
	}
	buf := make([]byte, size)
	err = windows.GetTokenInformation(token, windows.TokenIntegrityLevel, &buf[0], size, &size)
	if err != nil {
		return "Unknown"
	}
	label := (*windows.Tokenmandatorylabel)(unsafe.Pointer(&buf[0]))
	if label.Label.Sid == nil {
		return "Unknown"
	}
	count := label.Label.Sid.SubAuthorityCount()
	if count == 0 {
		return "Unknown"
	}
	// The last sub-authority holds the integrity level value
	level := label.Label.Sid.SubAuthority(uint32(count - 1))
	return integrityLevelToString(level)
}

// integrityLevelToString maps a RID value to a human-readable label.
func integrityLevelToString(level uint32) string {
	switch {
	case level >= 0x5000:
		return "Protected"
	case level >= 0x4000:
		return "System"
	case level >= 0x3000:
		return "High"
	case level >= 0x2100:
		return "Medium Plus"
	case level >= 0x2000:
		return "Medium"
	case level >= 0x1000:
		return "Low"
	default:
		return "Untrusted"
	}
}

// getTokenPrivileges retrieves the privilege list from a token.
// Returns nil on failure (never errors).
func getTokenPrivileges(token windows.Token) []coreps.PrivilegeEntry {
	privs, err := sec.TokenPrivileges(token)
	if err != nil || privs == nil {
		return nil
	}
	entries := make([]coreps.PrivilegeEntry, 0, len(privs))
	for _, p := range privs {
		attr := "Disabled"
		if p.Attributes.IsEnabled() {
			attr = "Enabled"
		}
		entries = append(entries, coreps.PrivilegeEntry{
			Name:       p.Name,
			Attributes: attr,
		})
	}
	return entries
}
