// Package mutexprofratebug — Gopher Workplace challenge.
package mutexprofratebug

// CyclesPerNanosecond is the fixed conversion this report uses to turn
// blocked cycles into wall time.
const CyclesPerNanosecond = 2

// Record is one row of a mutex profile: a call site, how many blocking events
// were sampled there, and how many cycles those sampled events blocked for.
//
// The profiler records approximately one in Rate events, so both numbers in a
// record are 1/Rate of the truth and both have to be scaled back up.
type Record struct {
	Site   string
	Count  int64
	Cycles int64
}

// Summary is the rate-corrected view of a set of records.
type Summary struct {
	// Contentions is the estimated number of blocking events.
	Contentions int64
	// Cycles is the estimated number of cycles spent blocked.
	Cycles int64
}

// Aggregate scales a set of sampled records back to full-population estimates.
// A rate of zero or less is treated as one.
//
// Examples:
//
//	Aggregate([{a 10 500}], 1)   => Summary{10, 500}
//	Aggregate([{a 10 500}], 100) => Summary{1000, 50000}
//	Aggregate(nil, 100)          => Summary{0, 0}
func Aggregate(recs []Record, rate int64) Summary {
	r := max(rate, 1)
	var s Summary
	for _, rec := range recs {
		s.Contentions += rec.Count * r
		// CHANGE CODE BELOW THIS LINE
		s.Cycles += rec.Cycles
		// CHANGE CODE ABOVE THIS LINE
	}
	return s
}

// AvgCyclesPerContention reports the mean cycles blocked per event, or 0 when
// there were none. It is a property of the workload, so it must come out the
// same whatever rate the profile was collected at.
//
// Examples:
//
//	Aggregate([{a 10 500}], 1).AvgCyclesPerContention()   => 50
//	Aggregate([{a 10 500}], 100).AvgCyclesPerContention() => 50
func (s Summary) AvgCyclesPerContention() int64 {
	if s.Contentions == 0 {
		return 0
	}
	return s.Cycles / s.Contentions
}

// BlockedNanos reports the estimated wall time spent blocked.
//
// Examples:
//
//	Summary{Contentions: 10, Cycles: 500}.BlockedNanos() => 250
func (s Summary) BlockedNanos() int64 {
	return s.Cycles / CyclesPerNanosecond
}

// Worst reports the site with the most estimated blocked cycles, and that
// estimate. Ties are broken by site name.
func Worst(recs []Record, rate int64) (string, int64) {
	best, bestCycles := "", int64(-1)
	for _, rec := range recs {
		c := Aggregate([]Record{rec}, rate).Cycles
		if c > bestCycles || (c == bestCycles && rec.Site < best) {
			best, bestCycles = rec.Site, c
		}
	}
	if bestCycles < 0 {
		return "", 0
	}
	return best, bestCycles
}
