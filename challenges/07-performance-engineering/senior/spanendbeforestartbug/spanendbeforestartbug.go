// Package spanendbeforestartbug — Gopher Workplace challenge.
package spanendbeforestartbug

// Span is one execution-trace interval. Spans are stitched together from
// events emitted on different threads, so a clock adjustment or a dropped end
// event can leave a span whose end is before its start. Such a span is
// malformed and contributes nothing.
type Span struct {
	Name    string
	StartNS int64
	EndNS   int64
}

// Valid reports whether a span describes a real interval.
//
// Examples:
//
//	Valid(Span{"a", 10, 20}) => true
//	Valid(Span{"a", 20, 10}) => false
func Valid(s Span) bool { return s.EndNS >= s.StartNS }

// TotalNS sums the duration of every valid span. Malformed spans are skipped
// rather than subtracted.
//
// Examples:
//
//	TotalNS([]Span{{"a", 0, 10}, {"b", 30, 20}}) => 10
func TotalNS(spans []Span) int64 {
	var total int64
	for _, s := range spans {
		// CHANGE CODE BELOW THIS LINE
		total += s.EndNS - s.StartNS
		// CHANGE CODE ABOVE THIS LINE
	}
	return total
}

// LongestName returns the name of the longest valid span, or "" when there is
// none.
//
// Examples:
//
//	LongestName([]Span{{"a", 0, 10}, {"b", 0, 5}}) => "a"
func LongestName(spans []Span) string {
	best := ""
	var bestDur int64 = -1
	for _, s := range spans {
		if !Valid(s) {
			continue
		}
		if d := s.EndNS - s.StartNS; d > bestDur {
			bestDur, best = d, s.Name
		}
	}
	return best
}

// DroppedCount reports how many spans were malformed.
//
// Examples:
//
//	DroppedCount([]Span{{"a", 20, 10}}) => 1
func DroppedCount(spans []Span) int {
	n := 0
	for _, s := range spans {
		if !Valid(s) {
			n++
		}
	}
	return n
}
