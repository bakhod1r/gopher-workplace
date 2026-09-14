// Package leaderlease — Gopher Workplace challenge.
package leaderlease

import (
	"sync"
	"time"
)

// Leader runs the singleton job — compaction, billing rollup, whatever must
// happen exactly once in the cluster — for as long as it holds the lease.
//
// The lease is the only thing that makes the job safe. It is granted for a
// fixed term and must be renewed; when a renewal fails, the lease *has already
// expired* as far as the rest of the cluster is concerned, and another node is
// entitled to start. Work done after that point is a second leader.
type Leader struct {
	// Now is the clock, so tests can drive time exactly.
	Now func() time.Time

	term time.Duration

	mu      sync.Mutex
	expires time.Time
	renewed int
}

// NewLeader returns a leader holding a lease for term.
func NewLeader(term time.Duration, now func() time.Time) *Leader {
	return &Leader{Now: now, term: term, expires: now().Add(term)}
}

// Renew extends the lease if renew reports success, and reports whether the
// leader still holds it.
func (l *Leader) Renew(renew func() bool) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	if !renew() {
		return false
	}

	l.renewed++
	l.expires = l.Now().Add(l.term)
	return true
}

// Renewals reports how many successful renewals there have been.
func (l *Leader) Renewals() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.renewed
}

// Do runs the singleton job if this node still holds the lease, and reports
// whether it ran.
//
// Examples:
//
//	lease renewed  => the job runs
//	lease expired  => the job does not run
func (l *Leader) Do(job func()) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	// CHANGE CODE BELOW THIS LINE
	// This node was granted the lease, so it is the leader.
	job()
	return true
	// CHANGE CODE ABOVE THIS LINE
}
