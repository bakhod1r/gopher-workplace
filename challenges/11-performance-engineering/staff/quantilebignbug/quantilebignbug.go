// Package quantilebignbug — Gopher Workplace challenge.
package quantilebignbug

// Bucket is one histogram bucket: every observation it holds is at most Upper.
// Buckets arrive sorted by Upper ascending.
type Bucket struct {
	Upper float64
	Count int64
}

// Quantile reports the upper bound of the bucket holding quantile q (0..1) of
// the observations. Counters run for weeks and a fleet-wide merge sums them,
// so the total may be far larger than any single process observed: the rank
// arithmetic must stay exact for totals in the tens of quadrillions.
//
// Examples:
//
//	Quantile([{1 10} {2 10}], 0.5) => 1
func Quantile(buckets []Bucket, q float64) float64 {
	var total int64
	for _, b := range buckets {
		total += b.Count
	}
	if total == 0 {
		return 0
	}
	// CHANGE CODE BELOW THIS LINE
	target := int64(q*1000) * total / 1000
	// CHANGE CODE ABOVE THIS LINE
	if target < 1 {
		target = 1
	}
	if target > total {
		target = total
	}
	var seen int64
	for _, b := range buckets {
		seen += b.Count
		if seen >= target {
			return b.Upper
		}
	}
	return buckets[len(buckets)-1].Upper
}
