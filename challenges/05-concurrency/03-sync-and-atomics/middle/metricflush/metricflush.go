// Package metricflush — Gopher Workplace challenge.
package metricflush

import (
	"sync"
	"sync/atomic"
)

// Collector accumulates counters that a background exporter ships upstream
// once a minute. The exporter must not stop the world to read them, and it
// must not miss increments that arrive while it is reading. The answer is
// double buffering: recording goroutines write into whichever window is
// current, and the exporter atomically swaps a fresh, empty window into place
// and then owns the old one outright.
type Collector struct {
	cur      atomic.Pointer[window]
	flushes  atomic.Int64
	recorded atomic.Int64
}

// window is one accumulation buffer. Once it has been swapped out and read,
// it is closed: a recorder that picked it up just before the swap must be told
// to go and find the new one instead of writing into a buffer nobody will read.
type window struct {
	mu     sync.Mutex
	counts map[string]int64
	closed bool
}

func newWindow() *window {
	return &window{counts: make(map[string]int64)}
}

// NewCollector returns a Collector with an empty current window.
//
// Examples:
//
//	NewCollector().Flushes()  => 0
//	NewCollector().Recorded() => 0
func NewCollector() *Collector {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Record adds n to a counter in whichever window is current. A non-positive n
// is ignored.
//
// Examples:
//
//	c := NewCollector(); c.Record("hits", 3); c.Flush()["hits"] => 3
//	c := NewCollector(); c.Record("hits", 0); c.Recorded()      => 0
func (c *Collector) Record(name string, n int64) {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Flush swaps in a fresh window and returns everything the old one collected.
// Recorders are never blocked for longer than a single map update.
//
// Examples:
//
//	c := NewCollector(); c.Record("hits", 1); c.Flush() => map[hits:1]
//	c.Flush()                                           => map[] (empty)
func (c *Collector) Flush() map[string]int64 {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Flushes returns how many times the window has been rotated.
func (c *Collector) Flushes() int64 { return c.flushes.Load() }

// Recorded returns the total ever recorded, across all windows.
func (c *Collector) Recorded() int64 { return c.recorded.Load() }

// Pending returns how many distinct counters the current window holds.
func (c *Collector) Pending() int {
	w := c.cur.Load()
	w.mu.Lock()
	defer w.mu.Unlock()
	return len(w.counts)
}
