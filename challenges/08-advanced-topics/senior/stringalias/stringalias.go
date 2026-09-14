// Package stringalias — Gopher Workplace challenge.
package stringalias

import "unsafe"

// Snapshot returns the current contents of b as a string that the caller
// may keep after b is reused or overwritten.
//
// unsafe.String does not allocate: it builds a string header over bytes
// someone else owns. That is the right tool inside a read-only window and
// the wrong one at the boundary where the value outlives the buffer.
//
// Examples:
//
//	Snapshot([]byte("alpha")) => "alpha", unaffected by later writes to the input
//	Snapshot([]byte{})        => ""
//	Snapshot(nil)             => ""
func Snapshot(b []byte) string {
	// CHANGE CODE BELOW THIS LINE
	return unsafe.String(unsafe.SliceData(b), len(b))
	// CHANGE CODE ABOVE THIS LINE
}

// Aliases reports whether s is backed by b's array rather than by storage of
// its own. It is what a caller uses to check the guarantee Snapshot makes.
func Aliases(s string, b []byte) bool {
	return len(s) > 0 && unsafe.StringData(s) == unsafe.SliceData(b)
}
