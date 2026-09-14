// Package chunkreaderboundbug — Gopher Workplace challenge.
package chunkreaderboundbug

// Chunks splits data into consecutive chunks of at most size bytes, so a large
// payload can be handed to a writer without copying it all at once. The final
// chunk is whatever is left over and may be shorter. A size of zero or less,
// or empty data, yields no chunks. The chunks are views into data, not copies.
//
// Examples:
//
//	Chunks([1 2 3 4 5], 2) => [[1 2] [3 4] [5]]
func Chunks(data []byte, size int) [][]byte {
	out := [][]byte{}
	if size <= 0 {
		return out
	}
	// CHANGE CODE BELOW THIS LINE
	for i := 0; i+size <= len(data); i += size {
		out = append(out, data[i:i+size])
	}
	// CHANGE CODE ABOVE THIS LINE
	return out
}
