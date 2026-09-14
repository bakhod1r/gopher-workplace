// Package runelen — Gopher Workplace challenge.
package runelen

// Measure returns the byte length of s, the number of runes in s counted with
// utf8.RuneCountInString, and the length of []rune(s).
//
// len(s) counts UTF-8 bytes, not characters; the rune count and len([]rune(s))
// agree with each other and are smaller whenever s holds a multi-byte rune.
//
// Examples:
//
//	Measure("go")   => 2, 2, 2
//	Measure("héllo") => 6, 5, 5
//	Measure("")     => 0, 0, 0
func Measure(s string) (bytes, runes, sliceLen int) {
	panic("not implemented")
}
