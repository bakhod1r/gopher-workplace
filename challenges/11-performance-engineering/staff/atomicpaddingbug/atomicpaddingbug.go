// Package atomicpaddingbug — Gopher Workplace challenge.
package atomicpaddingbug

import "sync/atomic"

// Stats counts events from many goroutines. The 64-bit counters are updated
// with atomic operations, so each must be 64-bit aligned: on 32-bit
// architectures an unaligned 64-bit atomic panics, and the alignment of a
// field depends on the fields declared before it.
type Stats struct {
	// CHANGE CODE BELOW THIS LINE
	enabled bool
	hits    int64
	misses  int64
	// CHANGE CODE ABOVE THIS LINE
}

// Enable turns collection on.
func (s *Stats) Enable() { s.enabled = true }

// Enabled reports whether collection is on.
func (s *Stats) Enabled() bool { return s.enabled }

// Hit records a hit.
func (s *Stats) Hit() { atomic.AddInt64(&s.hits, 1) }

// Miss records a miss.
func (s *Stats) Miss() { atomic.AddInt64(&s.misses, 1) }

// Hits reports the hit count.
func (s *Stats) Hits() int64 { return atomic.LoadInt64(&s.hits) }

// Misses reports the miss count.
func (s *Stats) Misses() int64 { return atomic.LoadInt64(&s.misses) }
