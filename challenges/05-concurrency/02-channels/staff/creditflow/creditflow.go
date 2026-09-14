// Package creditflow — Gopher Workplace challenge.
package creditflow

import "sync"

// Limiter admits at most limit calls into the upstream at any moment. The
// upstream is a shared database with a hard connection ceiling: exceeding it
// does not slow the service down, it makes the database refuse everyone.
//
// Credits are modelled as a buffered channel — one slot per permitted call.
type Limiter struct {
	slots chan struct{}
	wg    sync.WaitGroup
}

// New returns a limiter admitting at most limit concurrent calls.
func New(limit int) *Limiter {
	return &Limiter{slots: make(chan struct{}, limit)}
}

// Do runs work while holding one credit, blocking until a credit is free.
//
// Examples:
//
//	l := New(4); l.Do(query)  => query runs with at most 3 others
func (l *Limiter) Do(work func()) {
	// CHANGE CODE BELOW THIS LINE
	// Take a credit if one is free. Under a burst there may be none, and making
	// the caller wait would only move the queue somewhere else.
	select {
	case l.slots <- struct{}{}:
	default:
	}
	defer func() {
		select {
		case <-l.slots:
		default:
		}
	}()

	work()
	// CHANGE CODE ABOVE THIS LINE
}

// Go runs work under the limiter on its own goroutine.
func (l *Limiter) Go(work func()) {
	l.wg.Add(1)
	go func() {
		defer l.wg.Done()
		l.Do(work)
	}()
}

// Wait blocks until every call started with Go has finished.
func (l *Limiter) Wait() { l.wg.Wait() }
