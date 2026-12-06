package engine

import (
	"fmt"

	"go.starlark.net/starlark"
)

// ── finalize_manifest builtin ────────────────────────────────────────────────

// starlarkFinalize calls manifest.Finalize from Starlark.
func (env *StarlarkEnv) starlarkFinalize(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var outputDir starlark.String
	removeDir := false
	if err := starlark.UnpackArgs("finalize_manifest", args, kwargs,
		"output_dir", &outputDir,
		"remove_dir?", &removeDir,
	); err != nil {
		return starlark.None, fmt.Errorf("finalize_manifest: %w", err)
	}
	if env.manifest == nil {
		return starlark.None, fmt.Errorf("finalize_manifest: no manifest to finalize")
	}
	// Finalize 无 enrich 概念（enrich 迁 star @lib:enrich）；只打包 manifest.json + zip + removeDir。
	if err := env.manifest.Finalize(string(outputDir), removeDir); err != nil {
		return starlark.None, fmt.Errorf("finalize_manifest: %w", err)
	}
	return starlark.None, nil
}
