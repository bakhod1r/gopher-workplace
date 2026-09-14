// Package trimprefix — Gopher Workplace challenge.
package trimprefix

import "bytes"

// TrimPrefix returns b with prefix removed from the front, if present.
//
// The result is a view into b — no bytes are copied. When prefix does not
// match, b is returned unchanged.
//
// Examples:
//
//	TrimPrefix([]byte("id=7"), []byte("id=")) => []byte("7")
func TrimPrefix(b, prefix []byte) []byte {
	panic("not implemented")
}
