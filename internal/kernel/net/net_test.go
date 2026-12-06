package net

import (
	"os"
	"testing"
)

func TestGetEndpoints_Tcp4(t *testing.T) {
	endpoints, err := GetEndpoints("tcp", "4")
	if err != nil {
		t.Fatalf("GetEndpoints(tcp,4) failed: %v", err)
	}
	t.Logf("TCP4 endpoints: %d", len(endpoints))
	for _, ep := range endpoints {
		if ep.Protocol != "TCP4" {
			t.Errorf("expected protocol TCP4, got %s", ep.Protocol)
		}
	}
}

func TestGetEndpoints_Tcp6(t *testing.T) {
	endpoints, err := GetEndpoints("tcp", "6")
	if err != nil {
		t.Fatalf("GetEndpoints(tcp,6) failed: %v", err)
	}
	t.Logf("TCP6 endpoints: %d", len(endpoints))
}

func TestGetEndpoints_Udp4(t *testing.T) {
	endpoints, err := GetEndpoints("udp", "4")
	if err != nil {
		t.Fatalf("GetEndpoints(udp,4) failed: %v", err)
	}
	t.Logf("UDP4 endpoints: %d", len(endpoints))
}

func TestGetEndpoints_Udp6(t *testing.T) {
	endpoints, err := GetEndpoints("udp", "6")
	if err != nil {
		t.Fatalf("GetEndpoints(udp,6) failed: %v", err)
	}
	t.Logf("UDP6 endpoints: %d", len(endpoints))
}

func TestProcInfo_All(t *testing.T) {
	items, err := ProcInfo(-1)
	if err != nil {
		t.Fatalf("ProcInfo(-1) failed: %v", err)
	}
	t.Logf("Total network endpoints: %d", len(items))
}

func TestProcInfo_CurrentProcess(t *testing.T) {
	pid := int32(os.Getpid())
	items, err := ProcInfo(pid)
	if err != nil {
		t.Fatalf("ProcInfo(%d) failed: %v", pid, err)
	}
	t.Logf("Current process endpoints: %d", len(items))
}

func TestInterfaces(t *testing.T) {
	ifaces, err := Interfaces()
	if err != nil {
		t.Fatalf("Interfaces failed: %v", err)
	}
	if len(ifaces) == 0 {
		t.Fatal("expected at least one network interface")
	}
	for _, iface := range ifaces {
		t.Logf("Interface: Name=%q, IP=%q, MAC=%q, IsUp=%v", iface.Name, iface.IP, iface.MAC, iface.IsUp)
	}
}

func TestRoute(t *testing.T) {
	routes, err := Route()
	if err != nil {
		t.Fatalf("Route failed: %v", err)
	}
	if len(routes) == 0 {
		t.Fatal("expected at least one route entry")
	}
	for _, r := range routes {
		if r.Destination != "" {
			t.Logf("Route: %s -> %s (metric %d)", r.Destination, r.NextHop, r.Metric)
		}
	}
}

func TestGetEndpoints(t *testing.T) {
	tcp4, err := GetEndpoints("tcp", "4")
	if err != nil {
		t.Fatalf("GetEndpoints(tcp,4) failed: %v", err)
	}
	t.Logf("TCP4 via GetEndpoints: %d", len(tcp4))

	all, err := GetEndpoints("tcp", "")
	if err != nil {
		t.Fatalf("GetEndpoints(tcp,'') failed: %v", err)
	}
	t.Logf("TCP all via GetEndpoints: %d", len(all))
}

func TestGetEndpoints_Invalid(t *testing.T) {
	_, err := GetEndpoints("invalid", "4")
	if err == nil {
		t.Fatal("expected error for invalid protocol")
	}
}
