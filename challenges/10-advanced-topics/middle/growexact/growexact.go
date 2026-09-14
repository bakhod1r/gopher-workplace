// Package growexact — Gopher Workplace challenge.
package growexact

// Grow returns a slice with the same elements as a and room for n more
// appends without reallocating.
//
// If a already has the room, it is returned untouched. Otherwise a new array
// of exactly len(a)+n is allocated and the elements are copied.
//
// Examples:
//
//	Grow(make([]int, 2, 2), 6) => len 2, cap 8
func Grow(a []int, n int) []int {
	panic("not implemented")
}
