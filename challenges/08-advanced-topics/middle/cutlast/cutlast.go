// Package cutlast — Gopher Workplace challenge.
package cutlast

// CutLast splits s around the last occurrence of sep.
//
// Both results are substrings of s, so no bytes are copied. When sep is
// absent, before is s and after is empty.
//
// Examples:
//
//	CutLast("a/b/c", '/') => "a/b", "c", true
func CutLast(s string, sep byte) (before, after string, found bool) {
	panic("not implemented")
}
