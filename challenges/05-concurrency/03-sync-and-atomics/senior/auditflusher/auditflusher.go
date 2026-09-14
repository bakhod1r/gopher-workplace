// Package auditflusher — Gopher Workplace challenge.
package auditflusher

import "sync"

// Flusher buffers audit records and ships them in batches. The ticker calls
// Flush on a fixed interval, so most flushes find an empty buffer — a quiet
// service ticks thousands of times between records.
type Flusher struct {
	mu      sync.Mutex
	buf     []string
	flushed int
	batches int
}

// NewFlusher returns an empty flusher.
func NewFlusher() *Flusher {
	return &Flusher{}
}

// Record buffers one audit record.
//
// Examples:
//
//	f.Record("login"); f.Buffered()  => 1
func (f *Flusher) Record(record string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.buf = append(f.buf, record)
}

// Flush ships whatever is buffered and reports how many records went out. An
// empty buffer ships nothing and counts no batch.
//
// Examples:
//
//	f.Record("login"); f.Flush()  => 1
//	NewFlusher().Flush()          => 0
func (f *Flusher) Flush() int {
	// CHANGE CODE BELOW THIS LINE
	f.mu.Lock()
	if len(f.buf) == 0 {
		return 0
	}
	n := len(f.buf)
	f.buf = f.buf[:0]
	f.flushed += n
	f.batches++
	f.mu.Unlock()
	return n
	// CHANGE CODE ABOVE THIS LINE
}

// Buffered reports how many records are waiting.
func (f *Flusher) Buffered() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.buf)
}

// Flushed reports how many records have been shipped in total.
func (f *Flusher) Flushed() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.flushed
}

// Batches reports how many non-empty batches were shipped.
func (f *Flusher) Batches() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.batches
}
