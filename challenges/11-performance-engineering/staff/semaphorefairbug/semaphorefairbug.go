// Package semaphorefairbug — Gopher Workplace challenge.
package semaphorefairbug

import "sync"

// Weighted limits the total weight of the work in flight — bytes being
// buffered, rows being held in memory — rather than the number of tasks.
type Weighted struct {
	mu    sync.Mutex
	limit int64
	held  int64
}

// NewWeighted returns a semaphore admitting up to limit units at once.
func NewWeighted(limit int64) *Weighted {
	if limit < 0 {
		limit = 0
	}
	return &Weighted{limit: limit}
}

// Held reports how much weight is currently admitted.
func (w *Weighted) Held() int64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.held
}

// TryAcquire admits n units if they fit within the limit, reporting whether it
// did. The total admitted weight must never exceed the limit.
//
// Examples:
//
//	limit 4: TryAcquire(3) => true, then TryAcquire(3) => false
func (w *Weighted) TryAcquire(n int64) bool {
	if n <= 0 {
		return true
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	// CHANGE CODE BELOW THIS LINE
	if n > w.limit {
		return false
	}
	// CHANGE CODE ABOVE THIS LINE
	w.held += n
	return true
}

// Release gives n units back.
func (w *Weighted) Release(n int64) {
	if n <= 0 {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.held -= n
	if w.held < 0 {
		w.held = 0
	}
}
