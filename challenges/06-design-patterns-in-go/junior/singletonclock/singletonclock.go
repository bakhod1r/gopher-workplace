// Package singletonclock — Gopher Workplace challenge.
package singletonclock

import "time"

// Clock tells the time.
type Clock interface {
	Now() time.Time
}

// realClock is the production clock.
type realClock struct{}

// Now implements Clock.
func (realClock) Now() time.Time { return time.Now() }

// Fixed is a Clock that always reports the same instant, useful in tests.
type Fixed struct {
	T time.Time
}

// Now implements Clock.
func (f Fixed) Now() time.Time {
	// TODO(candidate): report the fixed instant.
	panic("not implemented")
}

// Stepper is a Clock that advances by Step on every call, starting at Start.
type Stepper struct {
	Start time.Time
	Step  time.Duration
	calls int
}

// Now implements Clock.
//
// The first call reports Start, the second Start+Step, and so on.
func (s *Stepper) Now() time.Time {
	// TODO(candidate): report the next instant.
	panic("not implemented")
}

// current is the process-wide clock. It is never nil.
var current Clock = realClock{}

// Set installs c as the process-wide clock and returns a function restoring the
// previous one, so a test can defer the restore. Setting a nil clock installs the
// real clock instead.
func Set(c Clock) (restore func()) {
	// TODO(candidate): swap the clock and hand back the undo.
	panic("not implemented")
}

// Now reports the current time according to the installed clock.
//
// Examples:
//
//	restore := Set(Fixed{T: someTime})
//	defer restore()
//	Now()  // someTime
func Now() time.Time {
	// TODO(candidate): read through the installed clock.
	panic("not implemented")
}

// Since reports how long has passed since t, according to the installed clock.
func Since(t time.Time) time.Duration {
	// TODO(candidate): use Now.
	panic("not implemented")
}
