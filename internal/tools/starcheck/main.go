// starcheck compiles every .star file in the repository's Starlark trees.
//
// It is the fast, platform-neutral dialect gate: it runs on ubuntu (no wcorefx),
// unlike the engine tests. It uses the same resolver/compiler path as the engine
// (starlark.SourceProgramOptions) with a permissive predeclared set, so it catches
// dialect errors such as top-level `if`/`for` that a bare syntax parse accepts.
// Load-graph existence is covered by TestActionLoadLabelGuard (samples/),
// TestExamplesCompile (examples/) and TestTemplateSelftest (template staging).
//
// Usage: go run ./internal/tools/starcheck
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"
)

var roots = []string{"starlark", "samples", "template", "examples"}

func main() {
	count := 0
	for _, root := range roots {
		err := filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() || !strings.HasSuffix(info.Name(), ".star") {
				return nil
			}
			src, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			opts := new(syntax.FileOptions)
			// @std:test is the only module allowed to recurse (engine豁免同一处).
			if strings.HasSuffix(filepath.ToSlash(p), "starlark/tools/test.star") {
				opts.Recursion = true
			}
			permissive := func(string) bool { return true }
			if _, _, err := starlark.SourceProgramOptions(opts, p, src, permissive); err != nil {
				return fmt.Errorf("%s: %w", p, err)
			}
			count++
			return nil
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "starcheck: %v\n", err)
			os.Exit(1)
		}
	}
	fmt.Printf("starcheck: %d .star files compiled\n", count)
}
