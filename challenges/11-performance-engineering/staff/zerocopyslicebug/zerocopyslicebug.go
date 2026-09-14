// Package zerocopyslicebug — Gopher Workplace challenge.
package zerocopyslicebug

// Head returns the first n bytes of a decode buffer as bytes the caller owns:
// the decoder reuses buf for the next record, so what Head returns must not
// change when it does. n above len(buf) returns the whole
// buffer's worth; n below 1 returns no bytes. The call allocates at most once.
//
// Examples:
//
//	Head([]byte("abcdef"), 3) => "abc", unaffected by later writes to buf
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
