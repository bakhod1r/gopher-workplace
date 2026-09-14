// Package failfasthalfopenbug — Gopher Workplace challenge.
package failfasthalfopenbug

import (
	"errors"
	"sync"
	"time"
)

// ErrOpen is returned instead of calling the upstream while the breaker is not
// admitting traffic.
var ErrOpen = errors.New("failfasthalfopenbug: circuit open")

// State is what the breaker is doing.
type State int

const (
	// Closed admits every call.
	Closed State = iota
	// Open admits none.
	Open
	// HalfOpen admits exactly one probe at a time.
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

// Breaker is a circuit breaker with a half-open probe.
//
// Half-open is the delicate state. The upstream has just been given time to
// recover and is, at best, fragile: it may have one worker back, a cold cache, a
// connection pool refilling. The breaker's job there is to ask *one* question —
// "are you back?" — and to keep refusing everybody else until it has the answer.
// Releasing the whole backlog at the first tick of the cooldown is how a
// recovering service is knocked over again, repeatedly, in a cycle that looks
// like flapping.
type Breaker struct {
	mu sync.Mutex

	threshold int
	cooldown  time.Duration
	now       func() time.Time

	state    State
	failures int
	openedAt time.Time

	// probing records that a half-open probe is in flight: while it is true the
	// breaker has already asked its one question and is waiting for the answer.
	probing bool

	calls int
}

// New builds a breaker that opens after threshold consecutive failures and
// probes once per cooldown.
func New(threshold int, cooldown time.Duration) *Breaker {
	return &Breaker{
		threshold: threshold,
		cooldown:  cooldown,
		now:       time.Now,
		state:     Closed,
	}
}

// SetClock replaces the breaker's clock.
func (b *Breaker) SetClock(now func() time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.now = now
}

// State reports the breaker's current state, taking the cooldown into account.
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

// Probing reports whether a half-open probe is in flight.
func (b *Breaker) Probing() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.probing
}

// UpstreamCalls reports how many times the breaker has invoked the function it
// guards.
func (b *Breaker) UpstreamCalls() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.calls
}

// record applies the outcome of an admitted call and releases the probe slot.
func (b *Breaker) record(err error, wasProbe bool) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if wasProbe {
		b.probing = false
	}
	if err == nil {
		b.failures = 0
		b.state = Closed
		return
	}
	b.failures++
	if b.failures >= b.threshold || wasProbe {
		b.state = Open
		b.openedAt = b.now()
	}
}

// CHANGE CODE BELOW THIS LINE

// Call runs fn through the breaker.
//
// Admission rules:
//   - closed: admitted;
//   - open: refused with ErrOpen, fn is not called;
//   - half-open: **exactly one** call is admitted as the probe, and everybody
//     else is refused with ErrOpen until that probe reports back. A successful
//     probe closes the breaker and normal traffic resumes; a failed one reopens
//     it for another cooldown.
//
// The probe slot is claimed before fn runs, and released when it returns. A
// thousand goroutines arriving the instant the cooldown expires must produce one
// upstream call, not a thousand.
//
// Examples:
//
//	// open breaker, cooldown just elapsed, 1000 concurrent callers:
//	b.UpstreamCalls()  => 1
//	// a successful probe:
//	b.Call(ok)         => nil, State() == Closed
//	// a failed probe:
//	b.Call(failing)    => the upstream error, State() == Open again
func (b *Breaker) Call(fn func() error) error {
	b.mu.Lock()

	state := b.stateLocked()
	if state == Open {
		b.mu.Unlock()
		return ErrOpen
	}
	isProbe := state == HalfOpen
	b.calls++
	b.mu.Unlock()

	err := fn()
	b.record(err, isProbe)
	return err
}

// CHANGE CODE ABOVE THIS LINE
