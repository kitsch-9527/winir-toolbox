package fs

import "testing"

func TestDiskFree_C(t *testing.T) {
	free, err := DiskFree("C:")
	if err != nil {
		t.Fatalf("DiskFree(C:) failed: %v", err)
	}
	if free == 0 {
		t.Errorf("DiskFree(C:) returned 0, want positive")
	}
}

func TestDiskFree_EmptyDrive_Error(t *testing.T) {
	_, err := DiskFree("")
	if err == nil {
		t.Error("expected error for empty volume")
	}
}
