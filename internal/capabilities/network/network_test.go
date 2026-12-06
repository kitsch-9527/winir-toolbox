package network

import (
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

func thread() *starlark.Thread { return &starlark.Thread{Name: "test"} }

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestNetworkPorts_ExtraArg(t *testing.T) {
	_, err := NetworkPorts(thread(), nil, starlark.Tuple{starlark.String("x")}, nil)
	if err == nil {
		t.Error("expected error for unexpected positional arg")
	}
	if err != nil && !strings.Contains(err.Error(), "network_ports") {
		t.Errorf("error %q missing 'network_ports' prefix", err)
	}
}

func TestNetworkWfp_ExtraArg(t *testing.T) {
	_, err := NetworkWfp(thread(), nil, starlark.Tuple{starlark.String("x")}, nil)
	if err == nil {
		t.Error("expected error for unexpected positional arg")
	}
	if err != nil && !strings.Contains(err.Error(), "network_wfp") {
		t.Errorf("error %q missing 'network_wfp' prefix", err)
	}
}

func TestNetworkIf_ExtraArg(t *testing.T) {
	_, err := NetworkIf(thread(), nil, starlark.Tuple{starlark.String("x")}, nil)
	if err == nil {
		t.Error("expected error for unexpected positional arg")
	}
	if err != nil && !strings.Contains(err.Error(), "network_if") {
		t.Errorf("error %q missing 'network_if' prefix", err)
	}
}

func TestNetworkRoute_ExtraArg(t *testing.T) {
	_, err := NetworkRoute(thread(), nil, starlark.Tuple{starlark.String("x")}, nil)
	if err == nil {
		t.Error("expected error for unexpected positional arg")
	}
	if err != nil && !strings.Contains(err.Error(), "network_route") {
		t.Errorf("error %q missing 'network_route' prefix", err)
	}
}

func TestNetworkAdapterDetail_ExtraArg(t *testing.T) {
	_, err := NetworkAdapterDetail(thread(), nil, starlark.Tuple{starlark.String("x")}, nil)
	if err == nil {
		t.Error("expected error for unexpected positional arg")
	}
	if err != nil && !strings.Contains(err.Error(), "network_adapter_detail") {
		t.Errorf("error %q missing 'network_adapter_detail' prefix", err)
	}
}

// ── Vista 守卫（模拟 XP，MajorVersion=5）──────────────────────────────────

func TestNetworkWfp_VistaGuard(t *testing.T) {
	orig := majorVersionFn
	majorVersionFn = func() uint32 { return 5 }
	defer func() { majorVersionFn = orig }()

	_, err := NetworkWfp(thread(), nil, starlark.Tuple{}, nil)
	if err == nil {
		t.Fatal("expected Vista guard error on XP")
	}
	if !strings.Contains(err.Error(), requireWinVistaMsg) {
		t.Errorf("error %q missing Vista message", err)
	}
}

func TestNetworkRoute_VistaGuard(t *testing.T) {
	orig := majorVersionFn
	majorVersionFn = func() uint32 { return 5 }
	defer func() { majorVersionFn = orig }()

	_, err := NetworkRoute(thread(), nil, starlark.Tuple{}, nil)
	if err == nil {
		t.Fatal("expected Vista guard error on XP")
	}
	if !strings.Contains(err.Error(), requireWinVistaMsg) {
		t.Errorf("error %q missing Vista message", err)
	}
}

// ── 行为（真实系统查询）────────────────────────────────────────────────────

func TestNetworkPorts_NoArgs_Runs(t *testing.T) {
	v, err := NetworkPorts(thread(), nil, starlark.Tuple{}, nil)
	if err != nil {
		t.Fatalf("NetworkPorts: %v", err)
	}
	if _, ok := v.(*starlark.List); !ok {
		t.Fatalf("result = %T, want *starlark.List", v)
	}
}

func TestNetworkPorts_TCP_Runs(t *testing.T) {
	v, err := NetworkPorts(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("tcp"), starlark.String("4")},
	})
	if err != nil {
		t.Fatalf("NetworkPorts(tcp=4): %v", err)
	}
	if _, ok := v.(*starlark.List); !ok {
		t.Fatalf("result = %T, want *starlark.List", v)
	}
}

func TestNetworkIf_Runs(t *testing.T) {
	v, err := NetworkIf(thread(), nil, starlark.Tuple{}, nil)
	if err != nil {
		t.Fatalf("NetworkIf: %v", err)
	}
	if _, ok := v.(*starlark.List); !ok {
		t.Fatalf("result = %T, want *starlark.List", v)
	}
}

func TestNetworkAdapterDetail_All(t *testing.T) {
	v, err := NetworkAdapterDetail(thread(), nil, starlark.Tuple{}, nil)
	if err != nil {
		t.Fatalf("NetworkAdapterDetail: %v", err)
	}
	lst, ok := v.(*starlark.List)
	if !ok {
		t.Fatalf("result = %T, want *starlark.List", v)
	}
	if lst.Len() == 0 {
		t.Fatal("expected at least one adapter")
	}
}

func TestNetworkAdapterDetail_ByName(t *testing.T) {
	// First get the list to find a name to query
	all, err := NetworkAdapterDetail(thread(), nil, starlark.Tuple{}, nil)
	if err != nil {
		t.Fatalf("NetworkAdapterDetail(all): %v", err)
	}
	lst := all.(*starlark.List)
	if lst.Len() == 0 {
		t.Skip("no adapters to test with")
	}
	first := lst.Index(0).(*starlark.Dict)
	name, _, _ := first.Get(starlark.String("name"))

	v, err := NetworkAdapterDetail(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("name"), name},
	})
	if err != nil {
		t.Fatalf("NetworkAdapterDetail(name=%v): %v", name, err)
	}
	d, ok := v.(*starlark.Dict)
	if !ok {
		t.Fatalf("result = %T, want *starlark.Dict (single adapter by name)", v)
	}
	got, _, _ := d.Get(starlark.String("name"))
	if got != name {
		t.Errorf("name = %v, want %v", got, name)
	}
}

func TestNetworkAdapterDetail_NotFound(t *testing.T) {
	_, err := NetworkAdapterDetail(thread(), nil, starlark.Tuple{}, []starlark.Tuple{
		{starlark.String("name"), starlark.String("__nonexistent__")},
	})
	if err == nil {
		t.Fatal("expected error for nonexistent adapter name")
	}
}
