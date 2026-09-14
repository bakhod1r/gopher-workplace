// Package drainlatch — Gopher Workplace challenge.
package drainlatch

import (
	"sync"
	"sync/atomic"
)

// Latch implements graceful shutdown for a request handler. On SIGTERM the
// process stops accepting new requests but must finish the ones already in
// flight before the container is killed. The latch does both halves: Enter
// refuses new work once draining has begun, and Drain blocks until the last
// in-flight request has called Exit. Handlers check the draining flag on every
// request, so that check is an atomic read rather than a lock acquisition.
type Latch struct {
	mu        sync.Mutex
	cond      *sync.Cond
	inflight  int
	peak      int
	draining  atomic.Bool
	admitted  atomic.Int64
	completed atomic.Int64
	refused   atomic.Int64
}

// NewLatch returns an open Latch.
//
// Examples:
//
//	NewLatch().Inflight() => 0
//	NewLatch().Draining() => false
func NewLatch() *Latch {
	// TODO(candidate): build the Latch and attach the Cond to its mutex.
	panic("not implemented")
}

// Enter registers a new request and reports whether it may proceed. Once
// draining has started it refuses, and the refusal is counted.
//
// Examples:
//
//	l := NewLatch(); l.Enter()              => true
//	l := NewLatch(); l.Drain(); l.Enter()   => false
func (l *Latch) Enter() bool {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Exit reports that an admitted request has finished. The last one out of a
// draining latch wakes the goroutine waiting in Drain.
//
// Examples:
//
//	l := NewLatch(); l.Enter(); l.Exit(); l.Inflight() => 0
func (l *Latch) Exit() {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Drain closes the latch to new work and blocks until every admitted request
// has finished. It returns the number of requests that completed. Calling it
// twice is harmless; the second call returns once the latch is already empty.
//
// Examples:
//
//	l := NewLatch(); l.Enter(); go l.Exit(); l.Drain() => 1
func (l *Latch) Drain() int64 {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Inflight returns how many admitted requests are still running.
func (l *Latch) Inflight() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.inflight
}

// Peak returns the highest number of simultaneous requests seen.
func (l *Latch) Peak() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.peak
}

// Draining reports whether shutdown has begun. It takes no lock.
func (l *Latch) Draining() bool { return l.draining.Load() }

// Admitted returns how many requests were let in.
func (l *Latch) Admitted() int64 { return l.admitted.Load() }

// Completed returns how many requests finished.
func (l *Latch) Completed() int64 { return l.completed.Load() }

// Refused returns how many requests were turned away by the drain.
func (l *Latch) Refused() int64 { return l.refused.Load() }
