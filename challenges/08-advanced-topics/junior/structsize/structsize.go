// Package structsize — Gopher Workplace challenge.
package structsize

import "unsafe"

// Small holds two bytes.
type Small struct {
	A byte
	B byte
}

// Big holds a byte and a 64-bit counter.
type Big struct {
	A byte
	N uint64
}

// Sizes reports unsafe.Sizeof for the two package types.
//
// Sizeof is a compile-time constant: it is the number of bytes the type
// occupies, padding included, not the size of anything it points at.
//
// Examples:
//
//	small is unsafe.Sizeof(Small{})
func Sizes() (small, big uintptr) {
	panic("not implemented")
}
