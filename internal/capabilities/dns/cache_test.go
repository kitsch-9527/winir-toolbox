package dns

import (
	"errors"
	"net"
	"strings"
	"testing"

	wcdns "github.com/kitsch-9527/wcorefx/dns"
	"go.starlark.net/starlark"
)

func thread() *starlark.Thread { return &starlark.Thread{Name: "test"} }

// ── UnpackArgs 契约 ───────────────────────────────────────────────────────

func TestDnsCache_ExtraArg(t *testing.T) {
	_, err := DnsCache(thread(), nil, starlark.Tuple{starlark.String("x")}, nil)
	if err == nil {
		t.Error("expected error for unexpected positional arg")
	}
	// 错误串自前缀下划线名
	if err != nil && !strings.Contains(err.Error(), "dns_cache") {
		t.Errorf("error %q missing 'dns_cache' prefix", err)
	}
}

// ── 行为（给定 wcorefx/dns.Cache 返回）─────────────────────────────────────

func TestDnsCache_ReturnsListOfDicts(t *testing.T) {
	orig := cacheFn
	cacheFn = func() ([]wcdns.DNSEntry, error) {
		return []wcdns.DNSEntry{
			{Name: "example.com", Data: net.IP{93, 184, 216, 34}, Type: 1, TTL: 300},
		}, nil
	}
	defer func() { cacheFn = orig }()

	v, err := DnsCache(thread(), nil, starlark.Tuple{}, nil)
	if err != nil {
		t.Fatalf("DnsCache failed: %v", err)
	}
	lst, ok := v.(*starlark.List)
	if !ok {
		t.Fatalf("result = %T, want *starlark.List", v)
	}
	if lst.Len() != 1 {
		t.Fatalf("list len = %d, want 1", lst.Len())
	}
	d, ok := lst.Index(0).(*starlark.Dict)
	if !ok {
		t.Fatalf("entry[0] = %T, want *starlark.Dict", lst.Index(0))
	}
	for _, key := range []string{"Name", "Data", "Type", "TTL"} {
		if _, found, gerr := d.Get(starlark.String(key)); gerr != nil || !found {
			t.Errorf("entry dict missing key %q", key)
		}
	}
}

func TestDnsCache_EmptyCache(t *testing.T) {
	orig := cacheFn
	cacheFn = func() ([]wcdns.DNSEntry, error) { return nil, nil }
	defer func() { cacheFn = orig }()

	v, err := DnsCache(thread(), nil, starlark.Tuple{}, nil)
	if err != nil {
		t.Fatalf("DnsCache failed: %v", err)
	}
	lst, ok := v.(*starlark.List)
	if !ok {
		t.Fatalf("result = %T, want *starlark.List (empty cache must be empty list, not None)", v)
	}
	if lst.Len() != 0 {
		t.Fatalf("list len = %d, want 0", lst.Len())
	}
}

func TestDnsCache_Error(t *testing.T) {
	orig := cacheFn
	cacheFn = func() ([]wcdns.DNSEntry, error) { return nil, errors.New("boom") }
	defer func() { cacheFn = orig }()

	_, err := DnsCache(thread(), nil, starlark.Tuple{}, nil)
	if err == nil {
		t.Fatal("expected error when cacheFn fails")
	}
	if !strings.Contains(err.Error(), "dns_cache") {
		t.Errorf("error %q missing 'dns_cache' prefix", err)
	}
}

// ── Vista 守卫（模拟 XP，MajorVersion=5）──────────────────────────────────

func TestDnsCache_VistaGuard(t *testing.T) {
	orig := majorVersionFn
	majorVersionFn = func() uint32 { return 5 }
	defer func() { majorVersionFn = orig }()

	_, err := DnsCache(thread(), nil, starlark.Tuple{}, nil)
	if err == nil {
		t.Fatal("expected Vista guard error on XP")
	}
	if !strings.Contains(err.Error(), requireWinVistaMsg) {
		t.Errorf("error %q missing Vista message", err)
	}
}
