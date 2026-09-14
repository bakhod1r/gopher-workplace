// Package zerofill — Gopher Workplace challenge.
package zerofill

// Reset empties both containers in place, so every holder of s or m sees the
// change: the elements of s become zero while its length and capacity stay as
// they were, and every entry of m is removed.
//
// It returns len(s), cap(s) and len(m) after the work. A nil slice or map is
// left alone and reports zeros.
//
// Examples:
//
//	Reset([]int{1,2,3}, map[string]int{"a":1}) => 3, 3, 0
func Reset(s []int, m map[string]int) (sLen, sCap, mLen int) {
	panic("not implemented")
}
