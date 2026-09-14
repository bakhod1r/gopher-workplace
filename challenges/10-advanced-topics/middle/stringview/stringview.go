// Package stringview — Gopher Workplace challenge.
package stringview

import "unsafe"

// View returns a string sharing b's bytes, with no copy.
//
// The result is only valid while b is not modified — mutating b after the
// call changes the string, which strings are not supposed to allow.
//
// Examples:
//
//	View([]byte("hi")) => "hi", sharing storage
func View(b []byte) string {
	panic("not implemented")
}
