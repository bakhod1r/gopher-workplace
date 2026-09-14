// Package appendcap — Gopher Workplace challenge.
package appendcap

// CapAfterAppends starts from a nil []int and appends n elements one at a
// time, returning the capacity of the resulting slice.
//
// Capacity grows in steps: it is enlarged only when an append would exceed it,
// so the returned value is at least n but usually larger. A negative n is
// treated as zero.
//
// Examples:
//
//	CapAfterAppends(0) => 0
//	CapAfterAppends(1) => 1
//	CapAfterAppends(3) => 4
func CapAfterAppends(n int) int {
	panic("not implemented")
}
