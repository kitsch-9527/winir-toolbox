// Package slices provides basic slice operations for Go 1.20 compatibility.
// This is a shim replacing the standard library "slices" package (added in Go 1.21).
package slices

// Clone returns a copy of the slice.
func Clone[S ~[]E, E any](s S) S {
	if s == nil {
		return nil
	}
	cp := make(S, len(s))
	copy(cp, s)
	return cp
}

// Contains reports whether v is present in s.
func Contains[S ~[]E, E comparable](s S, v E) bool {
	for _, e := range s {
		if e == v {
			return true
		}
	}
	return false
}
