// Package snapshotpair — Gopher Workplace challenge.
package snapshotpair

import "sync"

// Stats counts requests served and how many of them failed. The pair is
// published on the status page and drives the error-rate alert, so it has to be
// internally consistent: a snapshot showing more failures than requests fires a
// page for an error rate above 100%.
type Stats struct {
	mu     sync.Mutex
	served int64
	failed int64
}

// Record notes one request and whether it succeeded.
func (s *Stats) Record(ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.served++
	if !ok {
		s.failed++
	}
}

// Snapshot returns the two counters as they stood at one instant.
//
// Examples:
//
//	s.Record(true); s.Record(false); s.Snapshot()  => 2, 1
func (s *Stats) Snapshot() (served, failed int64) {
	// CHANGE CODE BELOW THIS LINE
	// Hold the lock for as short a time as possible: two quick reads instead of
	// one long critical section.
	s.mu.Lock()
	served = s.served
	s.mu.Unlock()

	s.mu.Lock()
	failed = s.failed
	s.mu.Unlock()

	return served, failed
	// CHANGE CODE ABOVE THIS LINE
}
