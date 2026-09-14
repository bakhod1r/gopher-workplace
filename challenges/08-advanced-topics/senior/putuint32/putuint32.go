// Package putuint32 — Gopher Workplace challenge.
package putuint32

import "encoding/binary"

// PutUint32 stores v little-endian at byte offset off in b.
//
// It reports false and writes nothing when the four bytes do not fit — a
// partial write would corrupt the record.
//
// Examples:
//
//	PutUint32(make([]byte, 8), 4, 7) => true
func PutUint32(b []byte, off int, v uint32) bool {
	panic("not implemented")
}
