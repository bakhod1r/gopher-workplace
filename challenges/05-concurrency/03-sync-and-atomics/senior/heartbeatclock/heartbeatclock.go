// Package heartbeatclock — Gopher Workplace challenge.
package heartbeatclock

import "sync/atomic"

// Monitor counts heartbeats from the worker fleet. Workers beat from their own
// goroutines while the health endpoint reads the totals, so the counters are
// plain int64 fields touched exclusively through sync/atomic.
type Monitor struct {
	beats  int64
	missed int64
}

// NewMonitor returns a monitor with both counters at zero.
func NewMonitor() *Monitor {
	return &Monitor{}
}

// Beat records one heartbeat.
//
// Examples:
//
//	m.Beat(); m.Beats()  => 1
func (m *Monitor) Beat() {
	atomic.AddInt64(&m.beats, 1)
}

// Miss records one missed heartbeat window.
//
// Examples:
//
//	m.Miss(); m.Missed()  => 1
func (m *Monitor) Miss() {
	atomic.AddInt64(&m.missed, 1)
}

// Beats returns the heartbeat count. The health endpoint calls this while
// workers are still beating.
//
// Examples:
//
//	NewMonitor().Beats()  => 0
func (m *Monitor) Beats() int64 {
	// CHANGE CODE BELOW THIS LINE
	return m.beats
	// CHANGE CODE ABOVE THIS LINE
}

// Missed returns the missed-window count.
func (m *Monitor) Missed() int64 {
	return atomic.LoadInt64(&m.missed)
}

// Healthy reports whether the fleet missed fewer windows than it sent beats.
func (m *Monitor) Healthy() bool {
	return m.Missed() < m.Beats()
}
