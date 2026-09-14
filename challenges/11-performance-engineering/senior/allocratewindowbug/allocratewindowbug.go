// Package allocratewindowbug — Gopher Workplace challenge.
package allocratewindowbug

// Reading is one runtime sample: TotalAlloc, which only ever grows, taken at
// AtMs milliseconds since the process started.
type Reading struct {
	AtMs  int64
	Total uint64
}

// Rates returns the allocation rate in bytes per second between each pair of
// consecutive readings, so n readings yield n-1 rates. Readings taken at the
// same millisecond as their predecessor are skipped. Fewer than two readings
// yield an empty result.
//
// Examples:
//
//	Rates([{0 1000} {1000 3000}]) => [2000]
func Rates(rs []Reading) []float64 {
	if len(rs) < 2 {
		return []float64{}
	}
	out := make([]float64, 0, len(rs)-1)
	for i := 1; i < len(rs); i++ {
		elapsed := float64(rs[i].AtMs-rs[i-1].AtMs) / 1000
		if elapsed <= 0 {
			continue
		}
		// CHANGE CODE BELOW THIS LINE
		bytes := float64(rs[i].Total)
		// CHANGE CODE ABOVE THIS LINE
		out = append(out, bytes/elapsed)
	}
	return out
}
