// Package zeroslice — Gopher Workplace challenge.
package zeroslice

// Zero sets every element of b to 0 and returns b.
//
// Length and capacity are unchanged — the same backing array is reused, so
// the caller's other views of it see the zeros too.
//
// Examples:
//
//	Zero([]int{1, 2}) => []int{0, 0}
func Zero(b []int) []int {
	panic("not implemented")
}
