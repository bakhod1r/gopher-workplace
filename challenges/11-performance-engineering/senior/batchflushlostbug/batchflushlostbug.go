// Package batchflushlostbug — Gopher Workplace challenge.
package batchflushlostbug

// FlushEvery batches items and calls flush once per full batch, and once more
// for the remainder when the input does not divide evenly. flush receives a
// slice that is only valid for the duration of the call.
//
// Examples:
//
//	FlushEvery([]int{1, 2, 3}, 2, f) => f([1 2]) then f([3])
func FlushEvery(items []int, size int, flush func([]int)) {
	if size <= 0 {
		return
	}
	batch := make([]int, 0, size)
	for _, it := range items {
		batch = append(batch, it)
		if len(batch) == size {
			flush(batch)
			batch = batch[:0]
		}
	}
	// CHANGE CODE BELOW THIS LINE
	if len(batch) == size {
		flush(batch)
	}
	// CHANGE CODE ABOVE THIS LINE
}

// BatchSizes reports the size of every batch FlushEvery produces.
//
// Examples:
//
//	BatchSizes(5, 2) => []int{2, 2, 1}
func BatchSizes(n, size int) []int {
	items := make([]int, n)
	var sizes []int
	FlushEvery(items, size, func(b []int) { sizes = append(sizes, len(b)) })
	return sizes
}

// SumBatched sums the items, going through the batching path.
//
// Examples:
//
//	SumBatched([]int{1, 2, 3}, 2) => 6
func SumBatched(items []int, size int) int {
	total := 0
	FlushEvery(items, size, func(b []int) {
		for _, v := range b {
			total += v
		}
	})
	return total
}
