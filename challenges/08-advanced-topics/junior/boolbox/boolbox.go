// Package boolbox — Gopher Workplace challenge.
package boolbox

// BoolPtr returns a pointer to a new variable holding v.
//
// Each call returns a distinct pointer, so callers can store per-item
// settings without sharing one variable.
//
// Examples:
//
//	p := BoolPtr(true); *p => true
func BoolPtr(v bool) *bool {
	panic("not implemented")
}
