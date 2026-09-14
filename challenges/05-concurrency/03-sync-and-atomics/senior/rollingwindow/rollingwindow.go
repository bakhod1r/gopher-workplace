// Package rollingwindow — Gopher Workplace challenge.
package rollingwindow

import "sync/atomic"

// Buckets is the number of one-second buckets in the window.
const Buckets = 4

// Window is a rolling request counter: request goroutines add into the bucket
// for the current second while the rate limiter sums the window. The buckets
// are plain int64 fields touched only through sync/atomic — a mutex here would
// serialise every request in the process.
type Window struct {
	buckets [Buckets]int64
}

// NewWindow returns an empty window.
func NewWindow() *Window {
	return &Window{}
}

// Observe adds n to one bucket.
//
// Examples:
//
//	w.Observe(0, 3); w.Sum()  => 3
func (w *Window) Observe(bucket int, n int64) {
	atomic.AddInt64(&w.buckets[bucket%Buckets], n)
}

// Reset zeroes one bucket as the window rolls past it.
func (w *Window) Reset(bucket int) {
	atomic.StoreInt64(&w.buckets[bucket%Buckets], 0)
}

// Bucket returns the count in one bucket.
func (w *Window) Bucket(bucket int) int64 {
	return atomic.LoadInt64(&w.buckets[bucket%Buckets])
}

// Sum returns the total across the window. The rate limiter calls it on every
// request, while other goroutines are still observing.
//
// Examples:
//
//	NewWindow().Sum()  => 0
func (w *Window) Sum() int64 {
	var total int64
	// CHANGE CODE BELOW THIS LINE
	for i := 0; i < Buckets; i++ {
		total += w.buckets[i]
	}
	// CHANGE CODE ABOVE THIS LINE
	return total
}
