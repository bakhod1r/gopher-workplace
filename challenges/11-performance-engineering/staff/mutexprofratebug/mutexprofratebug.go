// Package mutexprofratebug — Gopher Workplace challenge.
package mutexprofratebug

import "fmt"

// Record is one row of a captured mutex profile: the stack that unlocked a
// contended mutex, how many contention events were reported for it, and how
// much blocked time was reported, in nanoseconds. Both numbers are as the
// runtime reported them — sampled, not complete.
type Record struct {
	Stack       string
	Contentions int64
	DelayNanos  int64
}

// Scale converts a sampled mutex profile into an estimate of what actually
// happened. rate is the value the process passed to
// runtime.SetMutexProfileFraction: the runtime reports on average one of every
// rate contention events, so a reported number stands for rate events. rate 1
// means everything was reported and the estimate equals the capture.
//
// The input is not modified; the estimates are returned in a new slice in the
// same order. rate must be at least 1 — rate 0 means mutex profiling was off
// and the capture carries no information to scale.
//
// Examples:
//
//	Scale([{a 3 700}], 100) => [{a 300 70000}]
func Scale(recs []Record, rate int) ([]Record, error) {
	if rate < 1 {
		return nil, fmt.Errorf("mutex profile rate %d: profiling was disabled", rate)
	}
	out := make([]Record, len(recs))
	for i, r := range recs {
		// CHANGE CODE BELOW THIS LINE
		out[i] = Record{
			Stack:       r.Stack,
			Contentions: r.Contentions / int64(rate),
			DelayNanos:  r.DelayNanos / int64(rate),
		}
		// CHANGE CODE ABOVE THIS LINE
	}
	return out, nil
}

// TotalDelay reports the blocked time a set of records accounts for.
func TotalDelay(recs []Record) int64 {
	var t int64
	for _, r := range recs {
		t += r.DelayNanos
	}
	return t
}
