// Package reflectset — Gopher Workplace challenge.
package reflectset

import "reflect"

// SetInt stores n in the named int field of the struct pointed at by v.
//
// It reports whether the assignment happened. It does not happen unless v is
// a non-nil pointer to a struct and the field exists, is exported, and is an
// int.
//
// Examples:
//
//	SetInt(&s, "N", 5) => true, s.N == 5
func SetInt(v any, field string, n int) bool {
	panic("not implemented")
}
