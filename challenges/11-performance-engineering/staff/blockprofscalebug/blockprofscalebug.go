// Package blockprofscalebug — Gopher Workplace challenge.
package blockprofscalebug

import "sort"

// Sample is one row of a block-profile fixture: a blocking site, how many
// times it blocked, and the nanoseconds spent blocked per event.
type Sample struct {
	Site  string
	Count int64
	Nanos int64
}

// TotalDelay reports the total nanoseconds spent blocked across every sample.
//
// Examples:
//
//	TotalDelay([]Sample{{"a", 2, 100}})            => 200
//	TotalDelay([]Sample{{"a", 2, 100}, {"b", 1, 5}}) => 205
//	TotalDelay(nil)                                => 0
func TotalDelay(samples []Sample) int64 {
	var total int64
	for _, s := range samples {
		// CHANGE CODE BELOW THIS LINE
		total = int64(int32(total + s.Count*s.Nanos))
		// CHANGE CODE ABOVE THIS LINE
	}
	return total
}

// DelayBySite folds the samples into one total per blocking site.
//
// Examples:
//
//	DelayBySite([]Sample{{"a", 2, 100}, {"a", 1, 50}})["a"] => 250
func DelayBySite(samples []Sample) map[string]int64 {
	out := make(map[string]int64, len(samples))
	for _, s := range samples {
		out[s.Site] += TotalDelay([]Sample{s})
	}
	return out
}

// TopSite returns the site with the largest total delay, or "" when there
// are no samples. Ties go to the lexicographically smaller site.
//
// Examples:
//
//	TopSite([]Sample{{"a", 1, 10}, {"b", 1, 99}}) => "b"
func TopSite(samples []Sample) string {
	by := DelayBySite(samples)
	sites := make([]string, 0, len(by))
	for s := range by {
		sites = append(sites, s)
	}
	sort.Strings(sites)
	best := ""
	var bestVal int64 = -1
	for _, s := range sites {
		if by[s] > bestVal {
			best, bestVal = s, by[s]
		}
	}
	return best
}
