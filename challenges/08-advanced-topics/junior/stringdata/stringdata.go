// Package stringdata — Gopher Workplace challenge.
package stringdata

// ShareBytes reports whether a and b are backed by the same bytes: the same
// first byte address and the same length.
//
// unsafe.StringData returns a pointer to the first byte of a string's backing
// array. Assigning a string copies that pointer, while converting a []byte
// with string(b) copies the bytes into a new array.
//
// Examples:
//
//	s := "hello"; ShareBytes(s, s)               => true
//	b := []byte("hello"); ShareBytes(string(b), string(b)) => false
//	ShareBytes("hello", "hello"[:2])             => false
func ShareBytes(a, b string) bool {
	panic("not implemented")
}
