package engine

import "go.starlark.net/starlark"

// RunEntryKind describes the resolved entry family for a run request.
type RunEntryKind int

const (
	RunEntryKindUnknown RunEntryKind = iota
	RunEntryKindStar
	RunEntryKindStarc
	RunEntryKindTBP
)

// RunSourceKind describes how the executor materializes a repository provider.
type RunSourceKind int

const (
	// RunSourceEnvStdlib uses the standard-library root selected by the caller-owned env.
	RunSourceEnvStdlib RunSourceKind = iota
	RunSourceDisk
	RunSourceBundle
)

// RunSource is a pure-data provider descriptor resolved during planning.
// Bundle sources carry their already-decoded container file table; runtime providers are
// materialized only by the executor.
type RunSource struct {
	Kind  RunSourceKind
	Root  string
	Files map[string]string
}

// RunRequest captures the caller's high-level execution intent.
type RunRequest struct {
	EntryPath   string
	Argv        []string
	KeyHex      string
	TestContext *RunTestContext
}

// RunPlan is the resolved execution truth after planning.
// It stays pure data and carries no runtime objects.
type RunPlan struct {
	EntryKind      RunEntryKind
	ProjectRoot    string
	CanonicalEntry string
	StdlibSource   RunSource
	OfficialSource RunSource
	ProjectSource  RunSource
	Argv           []string
	TestContext    *ResolvedTestContext
	// Role/Needs：.tbp bundle 的能力 profile（candidate-capability）。Role 由 pack 写入
	// Bundle（""=unknown→运行时保守按 engage）；仅 TBP 入口有值，.star/.starc 为空串。
	Role  string   // ""(unknown) | "run" | "engage"
	Needs []string // 触及的 EngageOnly builtin 名（诊断）
}

// RunResult is the explicit output contract from execution.
type RunResult struct {
	Globals starlark.StringDict
}

// RunTestContext carries abstract test context from the caller into planning.
type RunTestContext struct {
	File string
}

// ResolvedTestContext is the concrete test context after planner resolution.
type ResolvedTestContext struct {
	File string
	Root string
}
