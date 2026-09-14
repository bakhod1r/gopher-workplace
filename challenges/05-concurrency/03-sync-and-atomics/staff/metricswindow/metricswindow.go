// Package metricswindow — Gopher Workplace challenge.
package metricswindow

import "sync"

// Window keeps the most recent latency samples for the p99 estimator. Request
// goroutines record samples; the estimator reads the window from its own
// goroutine every few seconds.
type Window struct {
	mu      sync.Mutex
	size    int
	samples []int64
}

// NewWindow returns a window holding at most size samples. A size of zero or
// less means one.
func NewWindow(size int) *Window {
	if size < 1 {
		size = 1
	}
	return &Window{size: size, samples: make([]int64, 0, size)}
}

// Record adds one latency sample, evicting the oldest when the window is full.
func (w *Window) Record(latency int64) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if len(w.samples) == w.size {
		copy(w.samples, w.samples[1:])
		w.samples = w.samples[:w.size-1]
	}
	w.samples = append(w.samples, latency)
}

// Recent returns a copy of the samples currently in the window, oldest first.
//
// Examples:
//
//	NewWindow(2): Record(1), Record(2)        => [1 2]
//	then Record(3)                            => [2 3]
//	NewWindow(3) with nothing recorded        => []
func (w *Window) Recent() []int64 {
	// CHANGE CODE BELOW THIS LINE
	out := make([]int64, len(w.samples))
	copy(out, w.samples)

	return out
	// CHANGE CODE ABOVE THIS LINE
}
