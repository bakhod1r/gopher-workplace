// Package profilepctbasebug — Gopher Workplace challenge.
package profilepctbasebug

// Row is one line of a top listing with its share of the profile.
type Row struct {
	Func string
	Flat int64
	Pct  float64
}

// Percentages fills in each function's share of the whole profile, so the
// shares of a complete profile sum to 100. Non-positive values are dropped,
// and the rows are returned ordered by flat descending, then name ascending.
//
// Examples:
//
//	Percentages({"a": 3, "b": 1}) => [{a 3 75} {b 1 25}]
func Percentages(flat map[string]int64) []Row {
	var basis int64
	for _, v := range flat {
		if v <= 0 {
			continue
		}
		// CHANGE CODE BELOW THIS LINE
		basis = max(basis, v)
		// CHANGE CODE ABOVE THIS LINE
	}
	out := make([]Row, 0, len(flat))
	if basis == 0 {
		return out
	}
	for fn, v := range flat {
		if v <= 0 {
			continue
		}
		out = append(out, Row{Func: fn, Flat: v, Pct: float64(v) / float64(basis) * 100})
	}
	sortRows(out)
	return out
}
