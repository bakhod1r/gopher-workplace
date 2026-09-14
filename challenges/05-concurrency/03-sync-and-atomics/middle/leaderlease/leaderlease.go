// Package leaderlease — Gopher Workplace challenge.
package leaderlease

import (
	"sync"
	"time"
)

// Lease is the single-leader lock for a cluster of workers. Exactly one node
// may hold it at a time, and it holds it only until the lease expires: a node
// that crashes cannot block the cluster forever, because its lease runs out on
// its own.
//
// The clock is injected so the tests can move time deliberately.
//
// A Lease is safe for concurrent use by any number of goroutines.
type Lease struct {
	mu     sync.Mutex
	holder string
	expiry time.Time
	ttl    time.Duration
	now    func() time.Time
}

// NewLease returns a lease with nobody holding it. Every grant lasts ttl from
// the moment it is made, and now supplies the current time.
//
// Examples:
//
//	l := NewLease(time.Second, time.Now); l.Holder() => "", false
func NewLease(ttl time.Duration, now func() time.Time) *Lease {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Acquire grants the lease to node and reports whether it got it. It succeeds
// when the lease is free, when it has expired under its previous holder, or
// when node already holds it. It fails while another node holds a live lease.
//
// Examples:
//
//	l.Acquire("a") => true
//	l.Acquire("b") => false   // while a's lease is live
func (l *Lease) Acquire(node string) bool {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Renew extends the current holder's lease by another full ttl. Only the live
// holder may renew: a node whose lease already expired must go back through
// Acquire, because the cluster may have moved on without it.
//
// Examples:
//
//	l.Acquire("a"); l.Renew("a") => true
//	l.Renew("b")                 => false
func (l *Lease) Renew(node string) bool {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Release gives up the lease. Only the current holder can release it, so a node
// that lost the lease cannot cancel its successor.
//
// Examples:
//
//	l.Acquire("a"); l.Release("a"); l.Holder() => "", false
func (l *Lease) Release(node string) {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Holder returns the node holding a live lease. An expired lease has no holder,
// whether or not anyone has noticed yet.
//
// Examples:
//
//	after the ttl elapses => "", false
func (l *Lease) Holder() (string, bool) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
