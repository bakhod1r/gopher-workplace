// Package trimbytes — Gopher Workplace challenge.
package trimbytes

// Trim removes prefix from the front of b and suffix from the back,
// each at most once and only when present.
//
// The result is a reslice of b, so it shares b's backing array and
// allocates nothing. A nil b reports nil.
//
// Examples:
//
//	Trim([]byte("<<hi>>"), []byte("<<"), []byte(">>")) => []byte("hi")
func Trim(b, prefix, suffix []byte) []byte {
	panic("not implemented")
}
