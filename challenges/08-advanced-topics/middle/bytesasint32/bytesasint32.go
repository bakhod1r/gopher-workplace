// Package bytesasint32 — Gopher Workplace challenge.
package bytesasint32

import "unsafe"

// Int32s reinterprets b as a slice of int32 without copying.
//
// It reports false when b's length is not a multiple of 4 or when its data
// pointer is not 4-byte aligned. The result shares b's storage.
//
// Examples:
//
//	Int32s(make([]byte, 8)) => a 2-element []int32, true
func Int32s(b []byte) ([]int32, bool) {
	panic("not implemented")
}
