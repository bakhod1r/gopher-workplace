// Package copybound — Gopher Workplace challenge.
package copybound

// Fit copies src into a fresh buffer of at most n bytes and returns exactly
// the bytes copied: min(len(src), n) of them, with no trailing padding.
//
// copy returns how many elements it moved, which is the length of the shorter
// side. Sizing the result from n instead leaves zeros behind whenever src is
// shorter. n below 1 returns an empty, non-nil slice.
//
// Examples:
//
//	Fit([]byte("hello"), 3) => []byte("hel")
//	Fit([]byte("hi"), 8)    => []byte("hi")
//	Fit(nil, 4)             => []byte{}
func Fit(src []byte, n int) []byte {
	if n < 0 {
		n = 0
	}
	dst := make([]byte, n)
	// CHANGE CODE BELOW THIS LINE
	copy(dst, src)
	return dst
	// CHANGE CODE ABOVE THIS LINE
}
