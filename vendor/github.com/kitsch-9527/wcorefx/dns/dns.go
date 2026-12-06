//go:build windows

// Package dns reads the cache of the resolver of Windows.
//
// The function that returns the cache and the structures that it holds are
// not documented, and the layout that they have differs between the
// versions of Windows: Cache reports a table that does not match the
// structure that this package knows as ErrLayout instead of reading what
// the bytes happen to look like.
package dns

import (
	"errors"
	"fmt"
	"net"
	"unsafe"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
)

// DNSEntry is an entry of the cache of the resolver.
type DNSEntry struct {
	Name string
	Data net.IP
	Type uint16
	TTL  uint32
}

// ErrLayout reports a cache table whose layout this package does not read.
var ErrLayout = errors.New("the DNS cache table has a layout that this package does not read")

// Cache returns the entries of the cache of the resolver.
//
// The table that Windows returns has a layout of its own for each version of
// Windows, and none of them is documented. Until the package reads the
// layout of a version, Cache reports ErrLayout.
func Cache() ([]DNSEntry, error) {
	var table unsafe.Pointer
	if err := winapi.DnsGetCacheDataTable(&table); err != nil {
		return nil, fmt.Errorf("query the DNS cache: %w", err)
	}
	if table == nil {
		return nil, nil
	}
	return nil, ErrLayout
}
