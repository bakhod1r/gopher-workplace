// Package chunkreaderboundbug — Gopher Workplace challenge.
package chunkreaderboundbug

// Chunks splits data into consecutive views of at most size bytes. The views
// alias data — no copying — so the final chunk is short whenever the length
// does not divide evenly.
//
// Examples:
//
//	Chunks([]byte("abcde"), 2) => [][]byte{"ab", "cd", "e"}
func Chunks(data []byte, size int) [][]byte {
	if size <= 0 {
		return nil
	}
	out := make([][]byte, 0, (len(data)+size-1)/size)
	for i := 0; i < len(data); i += size {
		// CHANGE CODE BELOW THIS LINE
		end := min(i+size, cap(data))
		// CHANGE CODE ABOVE THIS LINE
		out = append(out, data[i:end])
	}
	return out
}

// ChunkSizes reports the length of every chunk Chunks produces.
//
// Examples:
//
//	ChunkSizes([]byte("abcde"), 2) => []int{2, 2, 1}
func ChunkSizes(data []byte, size int) []int {
	chunks := Chunks(data, size)
	sizes := make([]int, 0, len(chunks))
	for _, c := range chunks {
		sizes = append(sizes, len(c))
	}
	return sizes
}

// CountBytes totals the bytes seen across every chunk. It must equal len(data).
//
// Examples:
//
//	CountBytes([]byte("abcde"), 2) => 5
func CountBytes(data []byte, size int) int {
	total := 0
	for _, c := range Chunks(data, size) {
		total += len(c)
	}
	return total
}
