// Package iterslice — Gopher Workplace challenge.
package iterslice

import "iter"

// Values returns an iterator over the elements of s, in order.
//
// The returned iter.Seq is a function: ranging over it calls the loop body once
// per element. An empty or nil slice yields nothing.
//
// Examples:
//
//	for v := range Values([]int{3, 1, 2}) { ... }  // 3, 1, 2
//	for v := range Values(nil) { ... }             // no iterations
func Values(s []int) iter.Seq[int] {
	// TODO(candidate): return a function that yields every element in order.
	panic("not implemented")
}

// Indexed returns an iterator over the index/element pairs of s, in order.
//
// Examples:
//
//	for i, v := range Indexed([]int{7, 8}) { ... }  // (0, 7), (1, 8)
func Indexed(s []int) iter.Seq2[int, int] {
	// TODO(candidate): return a function that yields (index, element) pairs.
	panic("not implemented")
}

// Collect drains seq into a fresh slice, preserving order.
//
// Collect always returns a non-nil slice, even for a sequence that yields
// nothing.
//
// Examples:
//
//	Collect(Values([]int{1, 2})) => []int{1, 2}
//	Collect(Values(nil))         => []int{}
func Collect(seq iter.Seq[int]) []int {
	// TODO(candidate): range over seq, appending each value to a result slice.
	panic("not implemented")
}
