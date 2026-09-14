// Package sharedarray — Gopher Workplace challenge.
package sharedarray

// Overlap reports whether a and b cover any of the same memory: writing
// through one would be visible through the other.
//
// Two slices cut from one array overlap when their element ranges intersect,
// even when their starts differ. A slice with no elements overlaps nothing.
//
// Examples:
//
//	base := make([]int, 4); Overlap(base[0:2], base[1:3]) => true
//	base := make([]int, 4); Overlap(base[0:2], base[2:4]) => false
//	Overlap(nil, nil)                                     => false
func Overlap(a, b []int) bool {
	panic("not implemented")
}
