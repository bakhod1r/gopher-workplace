// Package bytesledger — Gopher Workplace challenge.
package bytesledger

import "sync/atomic"

// Ledger tallies bytes served per response, for the egress bill. Every request
// goroutine calls Add; the billing job reads Total from another goroutine.
type Ledger struct {
	requests atomic.Int64
	bytes    int64
}

// Add records one response of n bytes.
//
// Examples:
//
//	Add(100); Add(50); Total()    => 150
//	Add(100); Requests()          => 1
func (l *Ledger) Add(n int64) {
	l.requests.Add(1)
	// CHANGE CODE BELOW THIS LINE
	l.bytes += n
	// CHANGE CODE ABOVE THIS LINE
}

// Total returns the bytes tallied so far.
func (l *Ledger) Total() int64 {
	return atomic.LoadInt64(&l.bytes)
}

// Requests returns the number of responses tallied.
func (l *Ledger) Requests() int64 {
	return l.requests.Load()
}
