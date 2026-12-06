package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
)

// PlanRun resolves a high-level run request into a pure-data run plan.
func PlanRun(req RunRequest) (RunPlan, error) {
	if req.EntryPath == "" {
		return RunPlan{}, fmt.Errorf("empty entry path")
	}

	abs, err := filepath.Abs(req.EntryPath)
	if err != nil {
		return RunPlan{}, fmt.Errorf("abs entry %q: %w", req.EntryPath, err)
	}
	if _, err := os.Stat(abs); err != nil {
		return RunPlan{}, fmt.Errorf("stat entry %q: %w", abs, err)
	}

	plan := RunPlan{Argv: append([]string(nil), req.Argv...)}

	// Windows 文件系统大小写不敏感：auto-mode 已按小写后缀发现 .tbp，
	// 分派也必须大小写不敏感（Incident.TBP 与 incident.tbp 等价）。
	ext := strings.ToLower(filepath.Ext(abs))
	switch ext {
	case ".tbp":
		bundle, err := OpenTBP(abs, req.KeyHex)
		if err != nil {
			return RunPlan{}, err
		}
		plan.EntryKind = RunEntryKindTBP
		plan.ProjectRoot = filepath.Dir(abs)
		plan.CanonicalEntry = bundle.Entry
		plan.StdlibSource = RunSource{Kind: RunSourceBundle, Files: bundle.Stdlib}
		plan.OfficialSource = RunSource{Kind: RunSourceBundle, Files: bundle.Stdlib}
		plan.ProjectSource = RunSource{Kind: RunSourceBundle, Files: bundle.Files}
		plan.Role = bundle.Role
		plan.Needs = bundle.Needs
	case ".starc":
		plan.EntryKind = RunEntryKindStarc
		plan.ProjectRoot = filepath.Dir(abs)
		name := strings.TrimSuffix(filepath.Base(abs), filepath.Ext(abs))
		plan.CanonicalEntry = "//" + name + ".star"
		plan.StdlibSource = RunSource{Kind: RunSourceEnvStdlib}
		plan.OfficialSource = RunSource{Kind: RunSourceEnvStdlib}
		plan.ProjectSource = RunSource{Kind: RunSourceDisk, Root: plan.ProjectRoot}
	case ".star":
		projectRoot, rel, err := starlarkrt.ProjectEntry(abs)
		if err != nil {
			return RunPlan{}, err
		}
		plan.EntryKind = RunEntryKindStar
		plan.ProjectRoot = projectRoot
		plan.CanonicalEntry = "//" + filepath.ToSlash(rel)
		plan.StdlibSource = RunSource{Kind: RunSourceEnvStdlib}
		plan.OfficialSource = RunSource{Kind: RunSourceEnvStdlib}
		plan.ProjectSource = RunSource{Kind: RunSourceDisk, Root: plan.ProjectRoot}
	default:
		return RunPlan{}, fmt.Errorf("unsupported entry %q", req.EntryPath)
	}

	if req.TestContext != nil {
		plan.TestContext = &ResolvedTestContext{
			File: req.TestContext.File,
			Root: plan.ProjectRoot,
		}
	}

	return plan, nil
}
