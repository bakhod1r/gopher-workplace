// Package unsafeslice — Gopher Workplace challenge.
package unsafeslice

// View returns a []int64 of length n over the storage of the array a,
// starting at a[0].
//
// The result is a view, not a copy: writing through it changes a.
//
// A nil a, an n below 1, or an n larger than the array reports nil.
//
// Examples:
//
//	View(&[4]int64{1, 2, 3, 4}, 2) => []int64{1, 2}
func View(a *[4]int64, n int) []int64 {
	panic("not implemented")
}
