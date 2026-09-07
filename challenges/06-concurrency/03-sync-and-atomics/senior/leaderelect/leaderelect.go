// Package leaderelect — Gopher Workplace challenge.
package leaderelect

import "sync/atomic"

// Election is the in-process side of leader election: every scheduler replica
// races to claim the lease, and exactly one may win. The claim is a single
// atomic word so the hot path takes no lock.
type Election struct {
	held    atomic.Bool
	winners atomic.Int64
	leader  atomic.Value // string
}

// NewElection returns an election with a free lease.
func NewElection() *Election {
	return &Election{}
}

// Acquire tries to claim the lease for node. It reports true for exactly one
// caller per term, however many replicas race for it.
//
// Examples:
//
//	e.Acquire("node-a")                     => true
//	e.Acquire("node-a"); e.Acquire("node-b") => false
func (e *Election) Acquire(node string) bool {
	// CHANGE CODE BELOW THIS LINE
	if e.held.Load() {
		return false
	}
	e.held.Store(true)
	// CHANGE CODE ABOVE THIS LINE
	e.winners.Add(1)
	e.leader.Store(node)
	return true
}

// Release gives the lease back, opening the next term.
func (e *Election) Release() {
	e.held.Store(false)
}

// Leader returns the node holding the lease, or "" when it is free.
func (e *Election) Leader() string {
	if !e.held.Load() {
		return ""
	}
	v := e.leader.Load()
	if v == nil {
		return ""
	}
	return v.(string)
}

// Winners reports how many times a caller was told it won the lease.
func (e *Election) Winners() int64 { return e.winners.Load() }
