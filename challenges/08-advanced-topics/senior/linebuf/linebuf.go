// Package linebuf — Gopher Workplace challenge.
package linebuf

// Lines appends each row followed by a newline to dst and returns it.
//
// The caller owns dst and reuses it across calls, so Lines allocates only
// when dst genuinely lacks the capacity.
//
// Examples:
//
//	Lines(buf[:0], []string{"a"}) => []byte("a\n")
func Lines(dst []byte, rows []string) []byte {
	panic("not implemented")
}
