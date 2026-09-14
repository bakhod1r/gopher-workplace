// Package blockratecountbug — Gopher Workplace challenge.
package blockratecountbug

import "sort"

// Sample is one aggregated block-profile record. The runtime records a
// blocking event with probability 1/rate, so Count and DelayNS are the
// *sampled* totals: multiply by the rate to estimate the real ones.
type Sample struct {
	Site    string
	Count   int64 // sampled blocking events
	DelayNS int64 // sampled blocked nanoseconds
}

// Site is an estimate of the real blocking behaviour at one call site.
type Site struct {
	Site    string
	Events  int64
	DelayNS int64
}

// Estimate scales sampled block-profile records back up to real totals and
// returns them ordered by delay, longest first, ties broken by site name.
//
// Examples:
//
//	Estimate([]Sample{{"a", 2, 100}}, 10) => []Site{{"a", 20, 1000}}
func Estimate(samples []Sample, rate int) []Site {
	if rate < 1 {
		rate = 1
	}
	byName := make(map[string]*Site)
	for _, s := range samples {
		e, ok := byName[s.Site]
		if !ok {
			e = &Site{Site: s.Site}
			byName[s.Site] = e
		}
		// CHANGE CODE BELOW THIS LINE
		e.Events += s.Count
		e.DelayNS += s.DelayNS * int64(rate)
		// CHANGE CODE ABOVE THIS LINE
	}
	out := make([]Site, 0, len(byName))
	for _, e := range byName {
		out = append(out, *e)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].DelayNS != out[j].DelayNS {
			return out[i].DelayNS > out[j].DelayNS
		}
		return out[i].Site < out[j].Site
	})
	return out
}

// MeanDelayNS returns the estimated average time one blocking event costs at
// a site: total delay divided by the number of events.
//
// Examples:
//
//	MeanDelayNS(Site{"a", 20, 1000}) => 50
func MeanDelayNS(s Site) float64 {
	if s.Events == 0 {
		return 0
	}
	return float64(s.DelayNS) / float64(s.Events)
}
