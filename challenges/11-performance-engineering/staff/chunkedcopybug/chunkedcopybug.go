// Package chunkedcopybug — Gopher Workplace challenge.
package chunkedcopybug

// Drain copies a capture buffer into one destination block, a chunk at a time,
// the way the profile writer hands it to the transport. Every byte of src must
// arrive, including the final chunk when len(src) is not a multiple of chunk.
//
// Drain allocates the destination once and returns it. A chunk size below one
// is treated as one.
//
// Examples:
//
//	Drain([]byte("abcde"), 2) => "abcde"
func Drain(src []byte, chunk int) []byte {
	if chunk < 1 {
		chunk = 1
	}
	dst := make([]byte, len(src))
	// CHANGE CODE BELOW THIS LINE
	for off := 0; off+chunk <= len(src); off += chunk {
		end := off + chunk
		copy(dst[off:end], src[off:end])
	}
	// CHANGE CODE ABOVE THIS LINE
	return dst
}
