// Package samepointee — Gopher Workplace challenge.
package samepointee

// Same reports whether a and b point at the same variable.
//
// Comparing the pointers compares addresses, not the values stored there.
// Two nil pointers are the same; a nil and a non-nil are not.
//
// Examples:
//
//	x := 1; Same(&x, &x) => true
func Same(a, b *int) bool {
	panic("not implemented")
}
