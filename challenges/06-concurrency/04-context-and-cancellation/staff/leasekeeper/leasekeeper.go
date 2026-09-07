// Package leasekeeper — Gopher Workplace challenge.
package leasekeeper

import (
	"context"
	"sync/atomic"
)

// Lease holds a slot in the connection pool for as long as its request runs.
// The slot is returned exactly once: either the request finishes and closes
// the lease, or the request is cancelled and the cancellation hook returns it.
// Returning it twice hands the same slot to two requests.
type Lease struct {
	stop      func() bool
	onRelease func()
	released  atomic.Int64
}

// Acquire takes a lease bound to ctx. If ctx is cancelled first, onRelease runs
// from the cancellation hook.
//
// Examples:
//
//	l := Acquire(ctx, ret); cancel(); l.Released()  => 1
//	l := Acquire(ctx, ret); l.Close(); l.Released() => 1
func Acquire(ctx context.Context, onRelease func()) *Lease {
	l := &Lease{onRelease: onRelease}
	l.stop = context.AfterFunc(ctx, l.release)
	return l
}

// release returns the slot. It is the only place that counts a release.
func (l *Lease) release() {
	l.released.Add(1)
	if l.onRelease != nil {
		l.onRelease()
	}
}

// Close ends the lease when the request finishes normally. It must return the
// slot exactly once across every combination of Close and cancellation.
//
// Examples:
//
//	l.Close(); l.Close(); l.Released()              => 1
//	cancel(); l.Close(); l.Released()               => 1
func (l *Lease) Close() {
	// CHANGE CODE BELOW THIS LINE
	l.stop()
	l.release()
	// CHANGE CODE ABOVE THIS LINE
}

// Released reports how many times this lease returned its slot.
func (l *Lease) Released() int64 { return l.released.Load() }
