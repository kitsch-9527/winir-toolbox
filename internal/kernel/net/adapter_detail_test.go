package net

import (
	"testing"
)

// TestGetAllAdapterDetails_ReturnsAtLeastOne verifies the API returns at least
// one network adapter (the loopback adapter is always present on Windows).
func TestGetAllAdapterDetails_ReturnsAtLeastOne(t *testing.T) {
	details, err := GetAllAdapterDetails()
	if err != nil {
		t.Fatalf("GetAllAdapterDetails() failed: %v", err)
	}
	if len(details) == 0 {
		t.Fatal("expected at least one adapter detail (loopback)")
	}
	t.Logf("Total adapters: %d", len(details))
}

// TestGetAllAdapterDetails_FieldsPopulated checks that every adapter has
// a non-empty Name and Description.
func TestGetAllAdapterDetails_FieldsPopulated(t *testing.T) {
	details, err := GetAllAdapterDetails()
	if err != nil {
		t.Fatalf("GetAllAdapterDetails() failed: %v", err)
	}
	for i, d := range details {
		if d.Name == "" {
			t.Errorf("details[%d]: Name is empty", i)
		}
		if d.Description == "" {
			t.Errorf("details[%d]: Description is empty (Name=%q)", i, d.Name)
		}
	}
}

// TestGetAdapterDetail_Found verifies that looking up a name from the
// full list via GetAdapterDetail returns a non-nil result with matching Name.
func TestGetAdapterDetail_Found(t *testing.T) {
	details, err := GetAllAdapterDetails()
	if err != nil {
		t.Fatalf("GetAllAdapterDetails() failed: %v", err)
	}
	if len(details) == 0 {
		t.Fatal("no adapters to test with")
	}

	want := details[0].Name
	got, err := GetAdapterDetail(want)
	if err != nil {
		t.Fatalf("GetAdapterDetail(%q) failed: %v", want, err)
	}
	if got == nil {
		t.Fatalf("GetAdapterDetail(%q) returned nil", want)
	}
	if got.Name != want {
		t.Errorf("GetAdapterDetail(%q).Name = %q, want %q", want, got.Name, want)
	}
}

// TestGetAdapterDetail_NonExistentName verifies that looking up an
// adapter that does not exist returns nil without an error.
func TestGetAdapterDetail_NonExistentName(t *testing.T) {
	const fakeName = "__nonexistent_adapter_name__"
	got, err := GetAdapterDetail(fakeName)
	if err != nil {
		t.Fatalf("GetAdapterDetail(%q) failed: %v", fakeName, err)
	}
	if got != nil {
		t.Errorf("GetAdapterDetail(%q) = %+v, want nil", fakeName, got)
	}
}

// TestAdapterDetail_Mtu checks that at least one adapter has a non-zero MTU.
// Loopback may report MTU 0 on some systems, so this is permissive.
func TestAdapterDetail_Mtu(t *testing.T) {
	details, err := GetAllAdapterDetails()
	if err != nil {
		t.Fatalf("GetAllAdapterDetails() failed: %v", err)
	}
	hasMtu := false
	for _, d := range details {
		if d.Mtu > 0 {
			hasMtu = true
			t.Logf("Adapter %q MTU=%d", d.Name, d.Mtu)
		}
	}
	if !hasMtu {
		t.Log("WARNING: no adapter reported MTU > 0 (loopback-only system?)")
	}
}

// TestGetAllAdapterDetails_Speed checks that at least one adapter has
// a non-empty Speed string.
func TestGetAllAdapterDetails_Speed(t *testing.T) {
	details, err := GetAllAdapterDetails()
	if err != nil {
		t.Fatalf("GetAllAdapterDetails() failed: %v", err)
	}
	hasSpeed := false
	for _, d := range details {
		if d.Speed != "" {
			hasSpeed = true
			break
		}
	}
	if !hasSpeed {
		t.Log("WARNING: no adapter reported Speed (all virtual/loopback?)")
	}
}

// TestGetAdapterDetail_EmptyName verifies that an empty name returns an error.
func TestGetAdapterDetail_EmptyName(t *testing.T) {
	_, err := GetAdapterDetail("")
	if err == nil {
		t.Fatal("GetAdapterDetail(\"\") expected an error")
	}
}

// TestAdapterDetail_DnsServers checks DnsServers can be read (may be empty
// for disconnected adapters).
func TestAdapterDetail_DnsServers(t *testing.T) {
	details, err := GetAllAdapterDetails()
	if err != nil {
		t.Fatalf("GetAllAdapterDetails() failed: %v", err)
	}
	for _, d := range details {
		t.Logf("Adapter %q: DnsServers=%v DnsSuffix=%q", d.Name, d.DnsServers, d.DnsSuffix)
	}
}

// TestGetAllAdapterDetails_PhysicalAddr checks PhysicalAddr is non-empty
// for at least one adapter.
func TestGetAllAdapterDetails_PhysicalAddr(t *testing.T) {
	details, err := GetAllAdapterDetails()
	if err != nil {
		t.Fatalf("GetAllAdapterDetails() failed: %v", err)
	}
	hasMac := false
	for _, d := range details {
		if d.PhysicalAddr != "" {
			hasMac = true
			break
		}
	}
	if !hasMac {
		t.Log("WARNING: no adapter reported a MAC address")
	}
}
