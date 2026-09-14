// Package dedupettl — Gopher Workplace challenge.
package dedupettl

import (
	"sync"
	"time"
)

// Window suppresses duplicate deliveries of the same message id. The upstream
// broker guarantees at-least-once delivery, so a retry of a message seen inside
// the window is a duplicate and must be dropped.
//
// The window is finite for a reason: this process handles millions of ids a day
// and remembering all of them forever is an out-of-memory kill, which is itself
// a duplicate-delivery storm once the pod restarts.
type Window struct {
	ttl time.Duration

	// Now is the clock, so tests can drive time exactly.
	Now func() time.Time

	mu   sync.Mutex
	seen map[string]time.Time
}

// NewWindow returns a window that remembers an id for ttl.
func NewWindow(ttl time.Duration, now func() time.Time) *Window {
	return &Window{ttl: ttl, Now: now, seen: make(map[string]time.Time)}
}

// Size reports how many ids the window is holding.
func (w *Window) Size() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return len(w.seen)
}

// FirstTime reports whether this id is new — that is, not seen within the last
// ttl — and records it.
//
// Examples:
//
//	FirstTime("m1") => true; FirstTime("m1") immediately => false
//	FirstTime("m1") again after ttl                       => true
func (w *Window) FirstTime(id string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	now := w.Now()

	// CHANGE CODE BELOW THIS LINE
	if _, ok := w.seen[id]; ok {
		return false
	}

	w.seen[id] = now
	return true
	// CHANGE CODE ABOVE THIS LINE
}
