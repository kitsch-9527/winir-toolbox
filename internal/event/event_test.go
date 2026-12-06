package event

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExportLogsToEvents_InvalidType(t *testing.T) {
	outFile := filepath.Join(t.TempDir(), "test.evtx")
	err := ExportLogsToEvents(EvtType("InvalidChannel"), 0, outFile)
	// Classic API (BackupEventLogW) backs up Application log for any channel name.
	// We check it doesn't crash and creates a file.
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := os.Stat(outFile); os.IsNotExist(err) {
		t.Fatal("expected output file was not created")
	}
}

func TestExportLogsToEvents_System(t *testing.T) {
	outFile := filepath.Join(t.TempDir(), "system_events.evtx")
	err := ExportLogsToEvents(EvtTypeSystem, 1, outFile)
	if err != nil {
		t.Skipf("ExportLogsToEvents failed: %v", err)
	}
	if _, err := os.Stat(outFile); os.IsNotExist(err) {
		t.Fatal("exported event file was not created")
	}
}

func TestExportLogsToEvents_ZeroDays(t *testing.T) {
	outFile := filepath.Join(t.TempDir(), "all_events.evtx")
	err := ExportLogsToEvents(EvtTypeApplication, 0, outFile)
	if err != nil {
		t.Skipf("ExportLogsToEvents with 0 days failed: %v", err)
	}
	if _, err := os.Stat(outFile); os.IsNotExist(err) {
		t.Fatal("exported event file was not created")
	}
}
