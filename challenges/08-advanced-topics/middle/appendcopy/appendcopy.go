// Package appendcopy — Gopher Workplace challenge.
package appendcopy

// AppendCopy returns dst with v appended, never writing into dst's spare
// capacity.
//
// The caller may hold other slices over the same array, so an append that
// lands in existing capacity would silently overwrite their elements.
//
// Examples:
//
//	AppendCopy(make([]int, 1, 8), 5) => []int{0, 5}, on a fresh array
func AppendCopy(dst []int, v int) []int {
	panic("not implemented")
}
