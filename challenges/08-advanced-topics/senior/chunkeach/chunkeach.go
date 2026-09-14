// Package chunkeach — Gopher Workplace challenge.
package chunkeach

// Each calls fn with successive sub-slices of a, each of length size
// except possibly the last.
//
// The chunks are views into a — nothing is copied and nothing is allocated.
// A size below 1 or a nil fn makes Each do nothing.
//
// Examples:
//
//	Each([]int{1, 2, 3}, 2, print) => [1 2], [3]
func Each(a []int, size int, fn func(chunk []int)) {
	panic("not implemented")
}
