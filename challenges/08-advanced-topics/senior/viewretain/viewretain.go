// Package viewretain — Gopher Workplace challenge.
package viewretain

// Head returns the first n bytes of buf as a value that is independent of
// buf: it must not share the backing array and must not keep the rest of
// the allocation reachable.
//
// A slice expression produces a window onto the same array. The window is
// short, the array is not, and the garbage collector keeps the whole array
// alive for as long as the window is referenced.
//
// Examples:
//
//	Head([]byte("hello world"), 5) => []byte("hello"), cap 5
//	Head([]byte("hi"), 10)         => []byte("hi"), cap 2
//	Head(nil, 3)                   => empty, cap 0
func Head(buf []byte, n int) []byte {
	if n < 0 {
		n = 0
	}
	if n > len(buf) {
		n = len(buf)
	}
	// CHANGE CODE BELOW THIS LINE
	return buf[:n]
	// CHANGE CODE ABOVE THIS LINE
}
