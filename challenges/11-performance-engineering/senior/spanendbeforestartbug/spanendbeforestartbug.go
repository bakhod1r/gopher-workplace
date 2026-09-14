// Package spanendbeforestartbug — Gopher Workplace challenge.
package spanendbeforestartbug

// Span is one trace span in microseconds.
type Span struct {
	Name  string
	Start int64
	End   int64
}

// Stats summarises a batch of spans.
type Stats struct {
	Total   int64 // summed duration of the usable spans
	Dropped int   // spans discarded as unusable
}

// Summarize sums the durations of the usable spans. A span whose End is before
// its Start comes from a clock that stepped mid-span: its duration is
// meaningless, so it is dropped and counted, never folded into the total. A
// zero-length span is legitimate and contributes 0.
//
// Examples:
//
//	Summarize([{a 0 10} {b 50 40}]) => {10 1}
func Summarize(spans []Span) Stats {
	var st Stats
	for _, s := range spans {
		// CHANGE CODE BELOW THIS LINE
		if s.End == s.Start {
			// CHANGE CODE ABOVE THIS LINE
			st.Dropped++
			continue
		}
		st.Total += s.End - s.Start
	}
	return st
}
