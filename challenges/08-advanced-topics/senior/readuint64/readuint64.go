// Package readuint64 — Gopher Workplace challenge.
package readuint64

import "encoding/binary"

// Uint64At reads the little-endian uint64 stored at byte offset off.
//
// It reports false rather than reading out of range. The read does not
// allocate and does not copy the eight bytes into a temporary.
//
// Examples:
//
//	Uint64At(buf, 0) => the first 8 bytes as a uint64, true
func Uint64At(b []byte, off int) (uint64, bool) {
	panic("not implemented")
}
