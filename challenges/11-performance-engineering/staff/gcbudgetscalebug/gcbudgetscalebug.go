// Package gcbudgetscalebug — Gopher Workplace challenge.
package gcbudgetscalebug

// Headroom returns the bytes the heap may grow before the next collection:
// with live bytes L and a growth target of G percent, the next cycle starts at
// L*(1+G/100), so the headroom is L*G/100.
func Headroom(liveBytes int64, growthPercent int) int64 {
	if liveBytes <= 0 || growthPercent <= 0 {
		return 0
	}
	return liveBytes * int64(growthPercent) / 100
}

// Budget returns how many bytes one batch may allocate if the whole run of
// batches is to fit inside the headroom: the headroom divided across the
// batches. Budget(L, G, n) * n never exceeds Headroom(L, G). A run of zero or
// negative batches has no budget.
//
// Examples:
//
//	Budget(1000, 100, 10) => 100
//	Budget(1000, 50, 5)   => 100
func Budget(liveBytes int64, growthPercent int, batches int) int64 {
	if batches <= 0 {
		return 0
	}
	// CHANGE CODE BELOW THIS LINE
	target := liveBytes + Headroom(liveBytes, growthPercent)
	return target / int64(batches)
	// CHANGE CODE ABOVE THIS LINE
}

// Batches returns how many batches of batchBytes fit in one GC cycle's
// headroom.
func Batches(liveBytes int64, growthPercent int, batchBytes int64) int64 {
	if batchBytes <= 0 {
		return 0
	}
	return Headroom(liveBytes, growthPercent) / batchBytes
}
