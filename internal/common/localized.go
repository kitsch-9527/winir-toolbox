package common

import (
	"golang.org/x/sys/windows"
)

// L creates a single‑language LocalizedText from a string. Both zh and en
// are set to the same value. Convenient for tests and inline construction.
func L(s string) LocalizedText {
	if s == "" {
		return nil
	}
	return LocalizedText{"zh": s, "en": s}
}

// LocalizedText holds language-keyed text variants ("zh"/"en") for a message.
//
// PickLang(lang) selects deterministically (exact → en → zh → any); Pick(cp)
// maps a console code page to a language first. String() returns the zh variant
// for backward compatibility with callers that expect Chinese text.
type LocalizedText map[string]string

// String implements fmt.Stringer. Returns the zh (Chinese) variant, or
// any non‑empty fallback. This ensures fmt.Errorf("%s", name) and similar
// keep working unchanged — they get the original Chinese text.
func (l LocalizedText) String() string {
	if l == nil {
		return ""
	}
	if s, ok := l["zh"]; ok && s != "" {
		return s
	}
	if s, ok := l["en"]; ok && s != "" {
		return s
	}
	for _, s := range l {
		if s != "" {
			return s
		}
	}
	return ""
}

// LangForCP maps Windows console output code pages to language codes.
var LangForCP = map[int]string{
	437:   "en", // OEM United States
	850:   "en", // OEM Multilingual Latin I
	1252:  "en", // Windows Latin I (ANSI)
	936:   "zh", // GBK (Chinese Simplified)
	950:   "zh", // Big5 (Chinese Traditional)
	65001: "en", // UTF-8
}

// DetectConsoleCP returns the Windows console output code page.
// Returns 65001 (UTF‑8) on error.
func DetectConsoleCP() int {
	cp, err := windows.GetConsoleOutputCP()
	if err != nil {
		return 65001
	}
	return int(cp)
}

// procGetUserDefaultLCID 是 kernel32.GetUserDefaultLCID（Win2000+，XP-safe）。
var procGetUserDefaultLCID = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetUserDefaultLCID")

// langFromLCID 由 LCID 主语言判断语言：LANG_CHINESE(0x04) → "zh"，否则 "en"。
// PRIMARYLANGID(lcid) = lcid & 0x3FF（LCID 低 16 位为 LANGID，主语言为其低 10 位）。
func langFromLCID(lcid uint32) string {
	if lcid&0x3FF == 0x04 {
		return "zh"
	}
	return "en"
}

// DetectSystemLang 返回系统默认语言（"zh"/"en"）。
// 基于 GetUserDefaultLCID，不受终端 CP 影响——旧 DetectConsoleCP 在
// Win11 Windows Terminal（ConPTY）下恒返回 65001，中文系统被误判为英文。
// 调用失败时回退项目默认 "zh"。
func DetectSystemLang() string {
	r, _, _ := procGetUserDefaultLCID.Call()
	if r == 0 {
		return "zh"
	}
	return langFromLCID(uint32(r))
}

// Pick selects the best text variant for the given Windows code page.
//
// Maps the code page to a language via LangForCP, then delegates the selection
// to PickLang — so every localization choice shares one deterministic chain.
// Unknown code pages (no mapping) fall back through the PickLang default chain.
func (l LocalizedText) Pick(cp int) string {
	if lang, ok := LangForCP[cp]; ok {
		return l.PickLang(lang)
	}
	return l.PickLang("")
}

// PickLang selects the text variant for the given language code ("zh"/"en").
//
// Selection order:
// 1. Exact language match
// 2. Fallback to "en"
// 3. Fallback to "zh"
// 4. Any non‑empty value
// 5. ""
//
// Deterministic: unlike iterating a map, the fallback order never depends on
// Go's random map iteration order. This is the single localization picker —
// auto-mode messages, log/assert strings, and output headers all route here.
func (l LocalizedText) PickLang(lang string) string {
	if l == nil {
		return ""
	}
	if s, ok := l[lang]; ok && s != "" {
		return s
	}
	for _, c := range []string{"en", "zh"} {
		if s, ok := l[c]; ok && s != "" {
			return s
		}
	}
	for _, s := range l {
		if s != "" {
			return s
		}
	}
	return ""
}
