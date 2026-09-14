// Package semaphorereleasebug — Gopher Workplace challenge.
package semaphorereleasebug

import "errors"

// ErrRejected is what a task returns when it declines to run.
var ErrRejected = errors.New("rejected")

// Semaphore bounds how many operations run at once. It is a buffered channel:
// a token in the channel is a permit that is currently free.
type Semaphore struct {
	tokens chan struct{}
}

// NewSemaphore builds a semaphore with n permits.
//
// Examples:
//
//	NewSemaphore(2).Available() => 2
func NewSemaphore(n int) *Semaphore {
	if n < 1 {
		n = 1
	}
	s := &Semaphore{tokens: make(chan struct{}, n)}
	for i := 0; i < n; i++ {
		s.tokens <- struct{}{}
	}
	return s
}

// Available reports how many permits are free right now.
func (s *Semaphore) Available() int { return len(s.tokens) }

// Cap reports the total number of permits.
func (s *Semaphore) Cap() int { return cap(s.tokens) }

// Acquire takes a permit, blocking until one is free.
func (s *Semaphore) Acquire() { <-s.tokens }

// Release returns a permit.
func (s *Semaphore) Release() { s.tokens <- struct{}{} }

// Do runs fn holding a permit and returns its error. The permit is returned
// however fn ends.
//
// Examples:
//
//	s := NewSemaphore(1); Do(s, func() error { return nil }); s.Available() => 1
func Do(s *Semaphore, fn func() error) error {
	s.Acquire()
	if err := fn(); err != nil {
		// CHANGE CODE BELOW THIS LINE
		return err
		// CHANGE CODE ABOVE THIS LINE
	}
	s.Release()
	return nil
}

// RunAll runs every task through the semaphore and counts the failures.
//
// Examples:
//
//	RunAll(NewSemaphore(2), tasks) => number of tasks that returned an error
func RunAll(s *Semaphore, tasks []func() error) int {
	failed := 0
	for _, t := range tasks {
		if err := Do(s, t); err != nil {
			failed++
		}
	}
	return failed
}
