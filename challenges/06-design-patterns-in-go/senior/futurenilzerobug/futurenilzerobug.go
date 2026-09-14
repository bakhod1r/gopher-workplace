// Package futurenilzerobug — Gopher Workplace challenge.
package futurenilzerobug

import "sync"

// Future is the result of work that is running somewhere else. It resolves once
// with a value and an error, and every reader sees that same pair.
//
// The zero Future is usable: `var f Future` is a perfectly good unresolved
// future, and so is a Future embedded in a struct that nobody remembered to
// build with New. Callers do exactly that — a Future field inside a cache entry,
// a job record, a request struct — so "zero value works" is part of the type's
// contract, not a nicety.
type Future struct {
	mu       sync.Mutex
	done     chan struct{}
	val      string
	err      error
	resolved bool
}

// New returns an unresolved Future. It is equivalent to `var f Future`; both are
// supported, and the type must behave identically either way.
func New() *Future {
	return &Future{done: make(chan struct{})}
}

// Resolve settles the future and reports whether this call did the settling. A
// second Resolve changes nothing and returns false.
func (f *Future) Resolve(val string, err error) bool {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.resolved {
		return false
	}
	f.val, f.err, f.resolved = val, err, true
	close(f.waitChanLocked())
	return true
}

// Get blocks until the future resolves and returns its value and error.
func (f *Future) Get() (string, error) {
	f.mu.Lock()
	ch := f.waitChanLocked()
	f.mu.Unlock()

	<-ch

	f.mu.Lock()
	defer f.mu.Unlock()
	return f.val, f.err
}

// Done reports whether the future has resolved, without blocking.
func (f *Future) Done() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.resolved
}

// TryGet reports the resolution without blocking. An unresolved future yields
// the zero value, a nil error and false.
func (f *Future) TryGet() (string, error, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if !f.resolved {
		return "", nil, false
	}
	return f.val, f.err, true
}

// Wait returns a channel that is closed when the future resolves, for callers
// that want to select on it alongside a context or a timer.
func (f *Future) Wait() <-chan struct{} {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.waitChanLocked()
}

// Go runs fn in its own goroutine and returns a Future for its result.
func Go(fn func() (string, error)) *Future {
	f := New()
	go func() { f.Resolve(fn()) }()
	return f
}

// CHANGE CODE BELOW THIS LINE

// waitChanLocked returns the channel that is closed on resolution. It is the one
// place the channel is obtained, so that every path — Get, Wait, Resolve — deals
// with the same channel, however the Future was built.
//
// The caller holds f.mu.
//
// Examples:
//
//	f := New()          // built with a channel
//	var z Future        // built without one
//	f.Resolve("a", nil) // both must work
//	z.Resolve("a", nil)
//	z.Get()             => "a", nil
func (f *Future) waitChanLocked() chan struct{} {
	return f.done
}

// CHANGE CODE ABOVE THIS LINE
