// Package futurechainbug — Gopher Workplace challenge.
package futurechainbug

import "sync"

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

// Get blocks until the future resolves and returns its value and error.
func (f *Future) Get() (string, error) {
	<-f.done
	return f.val, f.err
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

// Chain is a future derived from another one: when the source resolves, fn is
// applied to its value and the result becomes the chain's own resolution. An
// error from the source short-circuits — fn is not called.
//
// Chains are read like futures: many goroutines call Get, often several times
// each, and a chain of chains means the pattern nests. The cost of *reading* a
// derived future therefore has to be the cost of reading a future — chaining is
// a one-time act, not a per-read one.
type Chain struct {
	src *Future
	fn  func(string) (string, error)
	out *Future

	// start guards the one-time propagation from src to out.
	start sync.Once
}

// Then derives a chain from f.
func Then(f *Future, fn func(string) (string, error)) *Chain {
	return &Chain{src: f, fn: fn, out: New()}
}

// Done reports whether the chain has resolved.
func (c *Chain) Done() bool { return c.out.Done() }

// Wait returns a channel closed when the chain resolves.
func (c *Chain) Wait() <-chan struct{} { return c.out.Wait() }

// propagate copies the source's resolution into out, applying fn on success.
func (c *Chain) propagate() {
	val, err := c.src.Get()
	if err != nil {
		c.out.Resolve("", err)
		return
	}
	c.out.Resolve(c.fn(val))
}

// CHANGE CODE BELOW THIS LINE

// Get returns the chain's value and error, waiting for the source to resolve and
// fn to be applied.
//
// Reading a chain must cost what reading a future costs. Every read of an
// already-resolved chain must be free — no goroutine, no allocation — and a
// hundred concurrent readers of an unresolved chain must be a hundred readers of
// one propagation, not a hundred propagations.
//
// That is a leak question as much as a cost one: a goroutine started per read,
// waiting on a source that may never resolve, is one parked stack per read.
//
// Examples:
//
//	c := Then(f, strings.ToUpper-ish); f.Resolve("ok", nil)
//	c.Get()          => "OK", nil
//	c.Get()          => "OK", nil   // free: nothing started, nothing allocated
//	// and with 100 concurrent readers: fn still runs exactly once.
func (c *Chain) Get() (string, error) {
	go c.propagate()
	return c.out.Get()
}

// CHANGE CODE ABOVE THIS LINE
