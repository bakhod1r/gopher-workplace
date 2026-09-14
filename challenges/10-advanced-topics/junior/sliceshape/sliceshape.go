// Package sliceshape — Gopher Workplace challenge.
package sliceshape

// Shape returns the length and capacity of a.
//
// Length is how many elements are addressable; capacity is how many the
// backing array can hold from the slice's start before it must grow.
//
// Examples:
//
//	Shape(make([]int, 2, 8)) => 2, 8
func Shape(a []int) (length, capacity int) {
	panic("not implemented")
}
