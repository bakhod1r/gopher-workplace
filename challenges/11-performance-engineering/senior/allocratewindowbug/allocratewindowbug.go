// Package allocratewindowbug — Gopher Workplace challenge.
package allocratewindowbug

// MemSample is a runtime.MemStats reading taken at a moment in time.
// TotalAlloc is cumulative and only ever grows; HeapAlloc is the live heap and
// falls every time the collector runs.
type MemSample struct {
	AtNS       int64
	TotalAlloc uint64
	HeapAlloc  uint64
}

// AllocRate returns the allocation rate between two samples, in bytes per
// second. Samples that are not in order, or are at the same instant, have no
// rate.
//
// Examples:
//
//	AllocRate(MemSample{0, 0, 0}, MemSample{1e9, 1000, 1000}) => 1000
func AllocRate(a, b MemSample) float64 {
	if b.AtNS <= a.AtNS {
		return 0
	}
	// CHANGE CODE BELOW THIS LINE
	delta := b.HeapAlloc - a.HeapAlloc
	// CHANGE CODE ABOVE THIS LINE
	seconds := float64(b.AtNS-a.AtNS) / 1e9
	return float64(delta) / seconds
}

// PeakRate returns the highest rate between consecutive samples.
//
// Examples:
//
//	PeakRate(nil) => 0
func PeakRate(samples []MemSample) float64 {
	best := 0.0
	for i := 1; i < len(samples); i++ {
		if r := AllocRate(samples[i-1], samples[i]); r > best {
			best = r
		}
	}
	return best
}

// LiveHeapDelta reports how the live heap moved between two samples. Unlike
// the allocation rate, this one is expected to go negative.
//
// Examples:
//
//	LiveHeapDelta(MemSample{0, 0, 500}, MemSample{1, 0, 200}) => -300
func LiveHeapDelta(a, b MemSample) int64 {
	return int64(b.HeapAlloc) - int64(a.HeapAlloc)
}
