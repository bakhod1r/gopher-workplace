// Package bytesmeter — Gopher Workplace challenge.
package bytesmeter

import "sync/atomic"

// Meter tracks how many bytes the egress proxy has forwarded in the current
// billing window. Connection goroutines add to it constantly; the billing
// ticker rolls the window over. The counter is a plain int64 touched only
// through sync/atomic, so the data path takes no lock.
type Meter struct {
	total  int64
	rolled int64
}

// NewMeter returns a meter at zero.
func NewMeter() *Meter {
	return &Meter{}
}

// Add records n forwarded bytes.
//
// Examples:
//
//	m.Add(120); m.Total()  => 120
func (m *Meter) Add(n int64) {
	atomic.AddInt64(&m.total, n)
}

// Total returns the bytes forwarded in the current window.
func (m *Meter) Total() int64 {
	return atomic.LoadInt64(&m.total)
}

// Roll closes the billing window: it returns the bytes forwarded since the
// last roll and restarts the counter from zero. Connections keep forwarding
// while this runs.
//
// Examples:
//
//	m.Add(50); m.Roll()  => 50
//	m.Roll()             => 0
func (m *Meter) Roll() int64 {
	// CHANGE CODE BELOW THIS LINE
	n := atomic.LoadInt64(&m.total)
	m.total = 0
	// CHANGE CODE ABOVE THIS LINE
	atomic.AddInt64(&m.rolled, n)
	return n
}

// Rolled returns the bytes billed across all closed windows.
func (m *Meter) Rolled() int64 {
	return atomic.LoadInt64(&m.rolled)
}
