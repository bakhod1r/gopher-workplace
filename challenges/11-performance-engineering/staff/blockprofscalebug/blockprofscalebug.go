// Package blockprofscalebug — Gopher Workplace challenge.
package blockprofscalebug

// Record is one block-profile site as the runtime reports it: the number of
// blocking events that were sampled, and the nanoseconds those sampled events
// spent blocked.
type Record struct {
	Site   string
	Count  int64
	Nanos  int64
	Cycles int64
}

// Scale converts sampled block-profile records into an estimate of the whole
// population. The runtime records one blocking event in every rate, so each
// sampled quantity stands for rate of them: counts, nanoseconds and cycles are
// all scaled by the same single factor. A rate of one means every event was
// recorded and the records pass through unchanged.
//
// Scale returns a new slice and leaves its input untouched. A rate below one is
// treated as one.
//
// Examples:
//
//	Scale([{a 2 500 700}], 100) => [{a 200 50000 70000}]
func Scale(records []Record, rate int64) []Record {
	if rate < 1 {
		rate = 1
	}
	out := make([]Record, len(records))
	for i, r := range records {
		s := r
		s.Count = r.Count * rate
		s.Nanos = r.Nanos * rate
		// CHANGE CODE BELOW THIS LINE
		s.Cycles = r.Cycles * rate * rate
		// CHANGE CODE ABOVE THIS LINE
		out[i] = s
	}
	return out
}

// TotalNanos sums the blocked nanoseconds of a set of records.
func TotalNanos(records []Record) int64 {
	var t int64
	for _, r := range records {
		t += r.Nanos
	}
	return t
}
