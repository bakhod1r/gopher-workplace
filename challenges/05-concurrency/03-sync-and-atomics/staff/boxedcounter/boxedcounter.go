// Package boxedcounter — Gopher Workplace challenge.
package boxedcounter

import "sync/atomic"

// Watermark tracks the newest committed log offset. Every append updates it
// and the replication loop reads it constantly, so the update must be
// lock-free and must not allocate: this runs once per appended record.
type Watermark struct {
	// CHANGE CODE BELOW THIS LINE
	offset atomic.Value
}

// Set publishes a new committed offset.
func (w *Watermark) Set(offset int64) {
	w.offset.Store(offset)
}

// Get returns the newest committed offset, or 0 before the first Set.
//
// Examples:
//
//	zero value      => 0
//	Set(42); Get()  => 42
func (w *Watermark) Get() int64 {
	v := w.offset.Load()
	if v == nil {
		return 0
	}
	return v.(int64)
}

// CHANGE CODE ABOVE THIS LINE
