// Package futurectxbug — Gopher Workplace challenge.
package futurectxbug

import (
	"context"
	"sync"
)

// Future is the result of work running elsewhere. It resolves once; every reader
// sees the same value and error.
type Future struct {
	once sync.Once
	done chan struct{}
	val  string
	err  error
}

// New returns an unresolved Future.
func New() *Future {
	return &Future{done: make(chan struct{})}
}

// Resolve settles the future and reports whether this call did the settling.
func (f *Future) Resolve(val string, err error) bool {
	won := false
	f.once.Do(func() {
		f.val, f.err = val, err
		won = true
		close(f.done)
	})
	return won
}

// Done reports whether the future has resolved, without blocking.
func (f *Future) Done() bool {
	select {
	case <-f.done:
		return true
	default:
		return false
	}
}

// Wait returns a channel closed when the future resolves.
func (f *Future) Wait() <-chan struct{} { return f.done }

// Go runs fn in its own goroutine and returns a Future for its result.
func Go(fn func() (string, error)) *Future {
	f := New()
	go func() { f.Resolve(fn()) }()
	return f
}

// First returns a Future that resolves with whichever of the given futures
// resolves first. It is written on top of Get, so it inherits Get's behaviour
// around cancellation — including the waiting goroutines it does or does not
// leave behind.
func First(ctx context.Context, futures ...*Future) *Future {
	out := New()
	for _, f := range futures {
		go func() {
			val, err := f.Get(ctx)
			out.Resolve(val, err)
		}()
	}
	return out
}

// CHANGE CODE BELOW THIS LINE

// Get returns the future's value and error, waiting for it to resolve.
//
// The wait is bounded by ctx: if the context is cancelled or its deadline passes
// first, Get returns the zero value and ctx.Err(), and it returns *then* — not
// whenever the work eventually finishes. A caller that has given up must not be
// held by a future nobody is going to resolve.
//
// That matters beyond latency. Every goroutine parked in Get holds its stack, its
// captured request, and everything those reference; in a service where some
// futures never resolve, an unbounded wait is an unbounded goroutine leak.
//
// Get may be called any number of times, from any number of goroutines.
//
// Examples:
//
//	f.Resolve("ok", nil); f.Get(ctx)          => "ok", nil
//	unresolved.Get(cancelledCtx)              => "", context.Canceled
//	unresolved.Get(ctxWith20msDeadline)       => "", context.DeadlineExceeded
func (f *Future) Get(ctx context.Context) (string, error) {
	<-f.done
	return f.val, f.err
}

// CHANGE CODE ABOVE THIS LINE
