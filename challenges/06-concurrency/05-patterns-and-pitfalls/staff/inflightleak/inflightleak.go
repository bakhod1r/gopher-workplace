// Package inflightleak — Gopher Workplace challenge.
package inflightleak

import (
	"errors"
	"sync"
)

// ErrDuplicate is returned when a request id is already in flight.
var ErrDuplicate = errors.New("inflightleak: request already in flight")

// Tracker rejects a request whose id is already being processed — the mobile
// client retries aggressively, and processing the same payment twice is not a
// performance problem.
//
// The map holds only the requests *currently* in flight. This process is
// long-lived and handles millions of requests a day, so an id that is never
// removed is a permanent leak: memory grows without bound, and the id can never
// be legitimately retried again.
type Tracker struct {
	mu       sync.Mutex
	inflight map[string]struct{}
}

// NewTracker returns an empty tracker.
func NewTracker() *Tracker {
	return &Tracker{inflight: make(map[string]struct{})}
}

// InFlight reports how many requests are currently being processed.
func (t *Tracker) InFlight() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.inflight)
}

// Do processes one request, rejecting it if the same id is already in flight.
//
// Examples:
//
//	Do("r1", ok);   Do("r1", ok)  => both succeed, one after the other
//	Do("r1", fails)               => the error is returned and r1 is retryable
func (t *Tracker) Do(id string, process func() error) error {
	t.mu.Lock()
	if _, running := t.inflight[id]; running {
		t.mu.Unlock()
		return ErrDuplicate
	}
	t.inflight[id] = struct{}{}
	t.mu.Unlock()

	// CHANGE CODE BELOW THIS LINE
	if err := process(); err != nil {
		return err
	}

	t.mu.Lock()
	delete(t.inflight, id)
	t.mu.Unlock()

	return nil
	// CHANGE CODE ABOVE THIS LINE
}
