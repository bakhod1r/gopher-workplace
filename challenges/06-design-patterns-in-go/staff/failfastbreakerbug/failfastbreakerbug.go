// Package failfastbreakerbug — Gopher Workplace challenge.
package failfastbreakerbug

import (
	"errors"
	"sync"
	"time"
)

// ErrOpen is returned instead of calling the upstream while the breaker is open.
var ErrOpen = errors.New("failfastbreakerbug: circuit open")

// State is what the breaker is doing.
type State int

const (
	// Closed lets every call through.
	Closed State = iota
	// Open refuses every call without touching the upstream.
	Open
	// HalfOpen lets a single probe through to see whether the upstream is back.
	HalfOpen
)

// String implements fmt.Stringer.
func (s State) String() string {
	switch s {
	case Closed:
		return "closed"
	case Open:
		return "open"
	case HalfOpen:
		return "half-open"
	}
	return "unknown"
}

// Breaker is a circuit breaker: after Threshold consecutive failures it stops
// calling the upstream at all for Cooldown, then lets a probe through.
//
// The point is to fail fast. An upstream that is down does not get better
// because a thousand more requests pile onto it — each one costs a connection, a
// timeout's worth of latency, and a goroutine, on both sides. Failing without
// calling is the cheapest thing the process can do, and the kindest thing it can
// do to the upstream.
type Breaker struct {
	mu sync.Mutex

	threshold int
	cooldown  time.Duration
	// now is the clock. Tests replace it; production leaves it as time.Now.
	now func() time.Time

	state    State
	failures int
	openedAt time.Time

	calls int
}

// New builds a breaker that opens after threshold consecutive failures and stays
// open for cooldown.
func New(threshold int, cooldown time.Duration) *Breaker {
	return &Breaker{
		threshold: threshold,
		cooldown:  cooldown,
		now:       time.Now,
		state:     Closed,
	}
}

// SetClock replaces the breaker's clock. Tests use it to move time without
// sleeping.
func (b *Breaker) SetClock(now func() time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.now = now
}

// State reports the breaker's current state, taking the cooldown into account:
// an open breaker whose cooldown has elapsed reports HalfOpen.
func (b *Breaker) State() State {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.stateLocked()
}

func (b *Breaker) stateLocked() State {
	if b.state == Open && b.now().Sub(b.openedAt) >= b.cooldown {
		return HalfOpen
	}
	return b.state
}

// Failures reports the current run of consecutive failures.
func (b *Breaker) Failures() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.failures
}

// UpstreamCalls reports how many times the breaker has actually invoked the
// function it guards — the number the breaker exists to hold down.
func (b *Breaker) UpstreamCalls() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.calls
}

// CHANGE CODE BELOW THIS LINE

// Call runs fn through the breaker.
//
// Closed or half-open, fn is called and its outcome recorded: a success clears
// the failure run and closes the breaker, a failure extends the run. When the
// run reaches Threshold the breaker opens, and while it is open Call returns
// ErrOpen **without calling fn at all** — that is the entire product of a
// breaker, and the thing a caller is paying for.
//
// "Consecutive" is the accounting the threshold is defined in: a success in the
// middle of a bad run resets it, a failure after a failure extends it.
//
// Examples:
//
//	// threshold 5, upstream failing:
//	for range 1000 { b.Call(failing) }
//	b.State()            => Open
//	b.UpstreamCalls()    => 5, not 1000
//	// and one success closes it again:
//	b.Call(ok)           => nil, State() == Closed
func (b *Breaker) Call(fn func() error) error {
	b.mu.Lock()

	if b.stateLocked() == Open {
		b.mu.Unlock()
		return ErrOpen
	}
	b.calls++
	b.mu.Unlock()

	err := fn()

	b.mu.Lock()
	defer b.mu.Unlock()

	if err == nil {
		b.failures = 0
		b.state = Closed
		return nil
	}

	failures := b.failures + 1
	if failures >= b.threshold {
		b.state = Open
		b.openedAt = b.now()
	}
	return err
}

// CHANGE CODE ABOVE THIS LINE
