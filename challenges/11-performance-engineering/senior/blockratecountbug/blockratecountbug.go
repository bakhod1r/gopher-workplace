// Package blockratecountbug — Gopher Workplace challenge.
package blockratecountbug

// Site is one blocking call site as the block profiler reports it: how many
// blocking events were *sampled* there and the cycles those samples covered.
type Site struct {
	Name    string
	Samples int64
	Cycles  int64
}

// Estimate returns the estimated true number of blocking events per call site.
// The profiler records one event in every rate, so an observed sample stands
// for rate events. A rate of 1 profiles every event; rate <= 0 means profiling
// was off and every estimate is 0.
//
// Examples:
//
//	Estimate([{a 3 0}], 100) => {a: 300}
func Estimate(sites []Site, rate int) map[string]int64 {
	out := make(map[string]int64, len(sites))
	if rate <= 0 {
		for _, s := range sites {
			out[s.Name] = 0
		}
		return out
	}
	for _, s := range sites {
		// CHANGE CODE BELOW THIS LINE
		out[s.Name] += s.Samples
		// CHANGE CODE ABOVE THIS LINE
	}
	return out
}
