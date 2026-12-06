package main

import (
	"github.com/kitsch-9527/winir-toolbox/internal/engage"
)

func main() {
	executeEngage()
}

// executeEngage runs the toolbox-engage CLI. Double-click auto-mode belongs to
// toolbox-run; this binary always takes the explicit command path.
func executeEngage() {
	engage.ExecuteEngage()
}
