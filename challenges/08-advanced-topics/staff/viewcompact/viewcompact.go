// Package viewcompact — Gopher Workplace challenge.
package viewcompact

// Compact removes from rows every row that keep rejects, in place, preserving
// the order of the rows it keeps and reusing the caller's backing array.
//
// Rows are views into large payloads. Shortening the slice hides the dropped
// rows from every reader, and leaves the backing array still pointing at their
// payloads, so the collector cannot free them.
//
// Compact allocates nothing and returns the shortened slice.
//
// Examples:
//
//	Compact([][]byte{a, b, c}, keepEven) => [a c], and the freed slot is cleared
func Compact(rows [][]byte, keep func([]byte) bool) [][]byte {
	if keep == nil {
		return rows
	}
	n := 0
	for _, r := range rows {
		if keep(r) {
			rows[n] = r
			n++
		}
	}
	// CHANGE CODE BELOW THIS LINE
	return rows[:n]
	// CHANGE CODE ABOVE THIS LINE
}
