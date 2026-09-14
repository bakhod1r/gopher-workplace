// Package spinbackoffbug — Gopher Workplace challenge.
package spinbackoffbug

import (
	"runtime"
	"sync/atomic"
)

// Flag is a one-shot readiness flag other goroutines spin on.
type Flag struct {
	ready atomic.Bool
	spins atomic.Int64
}

// Set marks the flag ready.
func (f *Flag) Set() { f.ready.Store(true) }

// Spins reports how many times the waiter checked the flag.
func (f *Flag) Spins() int64 { return f.spins.Load() }

// Wait spins until the flag is ready, yielding the processor between checks so
// the goroutine that sets it can run, and gives up after budget checks.
// It reports whether the flag became ready. budget < 1 means one check.
//
// Examples:
//
//	Wait(100) on a flag nobody sets => false, after at most 100 checks
func (f *Flag) Wait(budget int) bool {
	if budget < 1 {
		budget = 1
	}
	// give the setter a chance before spinning at all
	runtime.Gosched()
	// CHANGE CODE BELOW THIS LINE
	for i := 0; ; i++ {
		f.spins.Add(1)
		if f.ready.Load() {
			return true
		}
	}
	// CHANGE CODE ABOVE THIS LINE
}
