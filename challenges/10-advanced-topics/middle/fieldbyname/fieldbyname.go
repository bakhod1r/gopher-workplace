// Package fieldbyname — Gopher Workplace challenge.
package fieldbyname

// Get returns the value of the exported struct field called name.
//
// v may be a struct or a pointer to a struct; a nil pointer, a
// non-struct, a missing field and an unexported field all report
// (nil, false) instead of panicking.
//
// Examples:
//
//	Get(struct{ N int }{7}, "N") => 7, true
func Get(v any, name string) (any, bool) {
	panic("not implemented")
}
