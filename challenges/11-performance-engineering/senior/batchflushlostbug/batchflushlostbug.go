// Package batchflushlostbug — Gopher Workplace challenge.
package batchflushlostbug

// Sink receives whole batches.
type Sink struct {
	Batches [][]string
}

// Write records one batch.
func (s *Sink) Write(batch []string) {
	s.Batches = append(s.Batches, append([]string(nil), batch...))
}

// Batcher groups records so the sink is written once per batch rather than
// once per record.
type Batcher struct {
	sink *Sink
	size int
	buf  []string
}

// NewBatcher returns a Batcher flushing every size records. size < 1 is
// treated as 1.
func NewBatcher(sink *Sink, size int) *Batcher {
	if size < 1 {
		size = 1
	}
	return &Batcher{sink: sink, size: size}
}

// Add queues one record, flushing when the batch is full.
func (b *Batcher) Add(rec string) {
	b.buf = append(b.buf, rec)
	if len(b.buf) >= b.size {
		b.flush()
	}
}

func (b *Batcher) flush() {
	if len(b.buf) == 0 {
		return
	}
	b.sink.Write(b.buf)
	b.buf = b.buf[:0]
}

// Close finishes the stream: every record that was added must have reached the
// sink by the time it returns, including a partly filled final batch.
//
// Examples:
//
//	size 3, Add a,b,c,d, Close => batches [a b c] and [d]
func (b *Batcher) Close() {
	// CHANGE CODE BELOW THIS LINE
	b.buf = b.buf[:0]
	// CHANGE CODE ABOVE THIS LINE
}
