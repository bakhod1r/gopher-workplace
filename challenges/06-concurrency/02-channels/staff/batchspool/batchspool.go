// Package batchspool — Gopher Workplace challenge.
package batchspool

// Doc is one document queued for bulk indexing.
type Doc struct {
	ID   string
	Body string
}

// Batch groups documents into fixed-size batches and sends each one to out,
// flushing whatever is left over when in is drained. The indexer downstream
// keeps the batches it receives — it retries them, and writes them out of order
// — so every batch handed over must stay exactly as it was sent.
//
// Examples:
//
//	Batch(in, out, 2) with 5 docs => batches of 2, 2 and 1
//	Batch(in, out, 0)             => size collapses to 1
func Batch(in <-chan Doc, out chan<- []Doc, size int) {
	if size < 1 {
		size = 1
	}
	// CHANGE CODE BELOW THIS LINE
	batch := make([]Doc, 0, size)
	for d := range in {
		batch = append(batch, d)
		if len(batch) == size {
			out <- batch
			batch = batch[:0]
		}
	}
	if len(batch) > 0 {
		out <- batch
	}
	// CHANGE CODE ABOVE THIS LINE
	close(out)
}
