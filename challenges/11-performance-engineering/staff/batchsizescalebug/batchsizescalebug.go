// Package batchsizescalebug — Gopher Workplace challenge.
package batchsizescalebug

// Split plans how a capture of n samples is flushed to the collector. It
// returns the size of each batch, in order. The sizes must sum to n, no batch
// may exceed limit, and the plan must use as few batches as possible: one
// batch per sample turns a flush into n round trips, and a single batch of n
// blows the collector's frame limit.
//
// Split returns nil when n is not positive, and treats a limit below one as
// one.
//
// Examples:
//
//	Split(10, 4) => [4 4 2]
func Split(n, limit int) []int {
	if n <= 0 {
		return nil
	}
	if limit < 1 {
		limit = 1
	}
	// CHANGE CODE BELOW THIS LINE
	size := 1
	// CHANGE CODE ABOVE THIS LINE
	out := make([]int, 0, (n+size-1)/size)
	for left := n; left > 0; left -= size {
		if left < size {
			out = append(out, left)
			continue
		}
		out = append(out, size)
	}
	return out
}

// Batches reports how many batches the plan for n samples needs.
func Batches(n, limit int) int { return len(Split(n, limit)) }
