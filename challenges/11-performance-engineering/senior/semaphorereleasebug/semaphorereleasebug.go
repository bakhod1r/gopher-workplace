// Package semaphorereleasebug — Gopher Workplace challenge.
package semaphorereleasebug

import "errors"

// ErrRejected reports that a task was refused because no slot was free.
var ErrRejected = errors.New("no slot available")

// Sem is a counting semaphore limiting how many tasks run at once.
type Sem struct {
	slots chan struct{}
}

// NewSem returns a semaphore with n slots.
func NewSem(n int) *Sem {
	if n < 0 {
		n = 0
	}
	return &Sem{slots: make(chan struct{}, n)}
}

// Free reports how many slots are currently available.
func (s *Sem) Free() int { return cap(s.slots) - len(s.slots) }

// Do runs fn while holding a slot and returns fn's error. If no slot is free
// it refuses immediately with ErrRejected. The slot is given back however fn
// ends — returning an error, or panicking.
//
// Examples:
//
//	Do(func() error { return nil }) => nil, and Free() is unchanged after
func (s *Sem) Do(fn func() error) error {
	select {
	case s.slots <- struct{}{}:
	default:
		return ErrRejected
	}
	// CHANGE CODE BELOW THIS LINE
	if err := fn(); err != nil {
		return err
	}
	<-s.slots
	return nil
	// CHANGE CODE ABOVE THIS LINE
}
