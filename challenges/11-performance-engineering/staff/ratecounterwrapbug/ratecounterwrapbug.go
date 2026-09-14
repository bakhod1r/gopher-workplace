// Package ratecounterwrapbug — Gopher Workplace challenge.
package ratecounterwrapbug

// Sample is one scrape of a monotonic counter: the timestamp in seconds and
// the counter value at that moment.
type Sample struct {
	T       float64
	Counter uint64
}

// Rate reports the per-second increase between two scrapes of a monotonic
// counter, and whether the pair yields a usable rate.
//
// A counter only ever goes up while the process lives. When a scrape comes
// back lower than the one before it the process restarted, so the interval
// spans a reset and no rate can be derived from it — the pair is discarded.
// Two scrapes with the same value are a real, usable rate of zero.
//
// Examples:
//
//	Rate({0 100}, {2 140}) => 20, true
func Rate(prev, cur Sample) (float64, bool) {
	if cur.T <= prev.T {
		return 0, false
	}
	// CHANGE CODE BELOW THIS LINE
	if cur.Counter == prev.Counter {
		return 0, false
	}
	// CHANGE CODE ABOVE THIS LINE
	delta := cur.Counter - prev.Counter
	return float64(delta) / (cur.T - prev.T), true
}

// MaxRate reports the largest usable rate over a series of scrapes. Scrapes
// spanning a restart contribute nothing.
func MaxRate(samples []Sample) float64 {
	max := 0.0
	for i := 1; i < len(samples); i++ {
		r, ok := Rate(samples[i-1], samples[i])
		if ok && r > max {
			max = r
		}
	}
	return max
}
