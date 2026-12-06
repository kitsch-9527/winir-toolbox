// Package engage implements the toolbox-engage CLI layer: the root command and
// the `collect <script>` subcommand.
//
// The package is used only by the toolbox-engage binary. Entry classification
// (.star/.starc/.tbp) and execution are handled by internal/engine; this layer
// wires flags (--lang, --key, --max-steps) and delegates to the runner.
package engage
