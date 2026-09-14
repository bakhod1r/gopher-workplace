// Package avgofavgbug — Gopher Workplace challenge.
package avgofavgbug

// Group is one endpoint's summary: its mean latency and how many requests it
// covers.
type Group struct {
	Name  string
	Mean  float64
	Count int64
}

// Overall combines per-group means back into one number. Because the groups
// cover different numbers of requests, each mean must be weighted by its
// count — the mean of the means is a different, wrong number. Groups with a
// non-positive count contribute nothing; no requests gives 0.
//
// Examples:
//
//	Overall([{a 100 1}, {b 1 999}]) => 1.099
func Overall(groups []Group) float64 {
	var sum float64
	var total int64
	for _, g := range groups {
		if g.Count <= 0 {
			continue
		}
		// CHANGE CODE BELOW THIS LINE
		sum += g.Mean
		total++
		// CHANGE CODE ABOVE THIS LINE
	}
	if total == 0 {
		return 0
	}
	return sum / float64(total)
}
