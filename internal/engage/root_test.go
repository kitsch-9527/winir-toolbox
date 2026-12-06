package engage

import "testing"

// TestEngageRootCmdNoAutoMode verifies the engage root command:
// - Use is "toolbox-engage";
// - --no-auto is not registered (auto-mode belongs to toolbox-run).
func TestEngageRootCmdNoAutoMode(t *testing.T) {
	if EngageRootCmd.Use != "toolbox-engage" {
		t.Errorf("EngageRootCmd.Use = %q, want toolbox-engage", EngageRootCmd.Use)
	}
	if f := EngageRootCmd.PersistentFlags().Lookup("no-auto"); f != nil {
		t.Error("--no-auto must NOT be registered on EngageRootCmd (auto-mode belongs to toolbox-run)")
	}
}
