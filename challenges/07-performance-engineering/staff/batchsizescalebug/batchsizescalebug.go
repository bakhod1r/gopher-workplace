// Package batchsizescalebug — Gopher Workplace challenge.
package batchsizescalebug

// MinBatch is the smallest batch the writer will ever flush.
const MinBatch = 16

// MaxFlushes is the number of flushes the writer is budgeted for, whatever
// the size of the input. Batches grow with the input so this ceiling holds.
const MaxFlushes = 64

// BatchSize picks the batch size for n records so that draining them costs
// at most MaxFlushes flushes, never using a batch smaller than MinBatch.
//
// Examples:
//
//	BatchSize(0)      => 16
//	BatchSize(100)    => 16
//	BatchSize(100000) => 1563
func BatchSize(n int) int {
	if n <= 0 {
		return MinBatch
	}
	// CHANGE CODE BELOW THIS LINE
	return max(MinBatch, MaxFlushes/n)
	// CHANGE CODE ABOVE THIS LINE
}

// Writer drains records in batches and counts how many flushes it needed.
type Writer struct {
	flushes int
	written int
	sum     int64
}

// NewWriter builds an empty writer.
//
// Examples:
//
//	NewWriter().Flushes() => 0
func NewWriter() *Writer { return &Writer{} }

// Flushes reports how many flushes the writer has performed.
func (w *Writer) Flushes() int { return w.flushes }

// Written reports how many records the writer has flushed.
func (w *Writer) Written() int { return w.written }

// Sum reports the total of every record flushed.
func (w *Writer) Sum() int64 { return w.sum }

// Drain writes every record in batches sized by BatchSize and returns the
// number of flushes it took.
//
// Examples:
//
//	NewWriter().Drain(make([]int64, 32))  => 2
//	NewWriter().Drain(nil)                => 0
func (w *Writer) Drain(records []int64) int {
	size := BatchSize(len(records))
	before := w.flushes
	for off := 0; off < len(records); off += size {
		end := min(off+size, len(records))
		w.flush(records[off:end])
	}
	return w.flushes - before
}

// flush accounts for one batch leaving the writer.
func (w *Writer) flush(batch []int64) {
	w.flushes++
	w.written += len(batch)
	for _, v := range batch {
		w.sum += v
	}
}
