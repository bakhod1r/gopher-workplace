// Package allocceilingbug — Gopher Workplace challenge.
package allocceilingbug

// Entry is one profile row.
type Entry struct {
	Name  string
	Value int64
}

// Hottest returns the entry with the largest value, ties going to the name
// that sorts first. It runs once per rendered panel over the full entry set,
// so it must be a single pass over the caller's slice that allocates nothing.
//
// Examples:
//
//	Hottest([{a 1} {b 3}]) => {b 3}, true
func Hottest(entries []Entry) (Entry, bool) {
	if len(entries) == 0 {
		return Entry{}, false
	}
	// CHANGE CODE BELOW THIS LINE
	scan := make([]Entry, len(entries))
	copy(scan, entries)
	// CHANGE CODE ABOVE THIS LINE
	best := scan[0]
	for _, e := range scan[1:] {
		if e.Value > best.Value || (e.Value == best.Value && e.Name < best.Name) {
			best = e
		}
	}
	return best, true
}
