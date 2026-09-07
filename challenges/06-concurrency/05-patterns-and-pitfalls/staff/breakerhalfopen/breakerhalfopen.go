// Package breakerhalfopen — Gopher Workplace challenge.
package breakerhalfopen

import (
	"errors"
	"sync"
	"time"
)

// ErrOpen is returned while the breaker is open.
var ErrOpen = errors.New("breakerhalfopen: circuit open")

// Breaker protects a backend that has been failing. After the cooldown it needs
// to find out whether the backend has recovered — and that probe must be a
// *single* request. A backend that has just come back is the least able thing in
// the system to absorb the whole queue at once, and knocking it over again
// restarts the outage with the breaker's help.
type Breaker struct {
	failures  int
	cooldown  time.Duration
	mu        sync.Mutex
	failCount int
	openedAt  time.Time
	probing   bool
}

// NewBreaker returns a closed breaker that opens after failures consecutive
// errors and probes again after cooldown.
func NewBreaker(failures int, cooldown time.Duration) *Breaker {
	return &Breaker{failures: failures, cooldown: cooldown}
}

// Do runs call if the breaker allows it.
//
// Examples:
//
//	after the cooldown, 100 callers  => exactly one probe reaches the backend
func (b *Breaker) Do(call func() error) error {
	if err := b.admit(); err != nil {
		return err
	}

	err := call()

	b.mu.Lock()
	defer b.mu.Unlock()
	b.probing = false
	if err != nil {
		b.failCount++
		if b.failCount >= b.failures {
			b.openedAt = time.Now()
		}
		return err
	}
	b.failCount = 0
	b.openedAt = time.Time{}
	return nil
}

// admit reports whether this caller may reach the backend.
func (b *Breaker) admit() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	open := !b.openedAt.IsZero()
	if !open {
		return nil
	}

	if time.Since(b.openedAt) < b.cooldown {
		return ErrOpen
	}

	// CHANGE CODE BELOW THIS LINE
	// The cooldown has passed: let the caller find out whether the backend is
	// back.
	b.probing = true
	return nil
	// CHANGE CODE ABOVE THIS LINE
}
