// Package setcheck — Gopher Workplace challenge.
package setcheck

import "reflect"

// SetInt stores n in the int field called name of the struct pointed at by p
// and reports whether it did.
//
// A field can only be written through reflection when the value is addressable
// and the field is exported; reflect reports that through CanSet. Writing
// without asking panics on an unexported field, which turns a caller's bad
// field name into a crash.
//
// Examples:
//
//	type T struct{ N int; hidden int }
//	SetInt(&T{}, "N", 7)      => true
//	SetInt(&T{}, "hidden", 7) => false
//	SetInt(&T{}, "missing", 7) => false
func SetInt(p any, name string, n int64) bool {
	rv := reflect.ValueOf(p)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return false
	}
	rv = rv.Elem()
	if rv.Kind() != reflect.Struct {
		return false
	}
	f := rv.FieldByName(name)
	if !f.IsValid() || f.Kind() != reflect.Int {
		return false
	}
	// CHANGE CODE BELOW THIS LINE
	f.SetInt(n)
	return true
	// CHANGE CODE ABOVE THIS LINE
}
