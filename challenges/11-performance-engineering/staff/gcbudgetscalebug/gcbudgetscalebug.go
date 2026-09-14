// Package gcbudgetscalebug — Gopher Workplace challenge.
package gcbudgetscalebug

// Budget describes a heap goal the way GOGC does: the next collection is
// triggered once the heap reaches the live set plus GOGC percent of it.
// GOGC arrives from a config field and is therefore an int32.
type Budget struct {
	// LiveBytes is the live heap measured at the end of the last cycle.
	LiveBytes int64
	// GOGC is the growth percentage, as in the GOGC environment variable.
	GOGC int32
}

// Target is the heap size, in bytes, that triggers the next collection:
// LiveBytes * (100 + GOGC) / 100.
//
// Examples:
//
//	Budget{LiveBytes: 4 << 20, GOGC: 100}.Target() => 8388608
//	Budget{LiveBytes: 1 << 20, GOGC: 50}.Target() => 1572864
//	Budget{LiveBytes: 8 << 30, GOGC: 100}.Target() => 17179869184
func (b Budget) Target() int64 {
	if b.LiveBytes <= 0 {
		return 0
	}
	// CHANGE CODE BELOW THIS LINE
	return int64(int32(b.LiveBytes) * (100 + b.GOGC) / 100)
	// CHANGE CODE ABOVE THIS LINE
}

// Headroom is how many bytes may still be allocated before the next
// collection.
//
// Examples:
//
//	Budget{LiveBytes: 4 << 20, GOGC: 100}.Headroom() => 4194304
func (b Budget) Headroom() int64 {
	return b.Target() - b.LiveBytes
}

// TuneGOGC returns the GOGC value that puts the heap goal at target bytes for
// the given live set.
//
// Examples:
//
//	TuneGOGC(1<<20, 2<<20) => 100
func TuneGOGC(liveBytes, target int64) int32 {
	if liveBytes <= 0 {
		return 100
	}
	return int32((target - liveBytes) * 100 / liveBytes)
}
