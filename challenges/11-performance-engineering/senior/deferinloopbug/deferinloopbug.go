// Package deferinloopbug — Gopher Workplace challenge.
package deferinloopbug

// Tracker stands in for a limited resource — a file handle, a connection, a
// lease. It records how many are open at once.
type Tracker struct {
	open int
	max  int
}

// Open takes one resource.
func (t *Tracker) Open() { t.open++; t.max = max(t.max, t.open) }

// Close returns one.
func (t *Tracker) Close() { t.open-- }

// Peak reports the greatest number held at any one time.
func (t *Tracker) Peak() int { return t.max }

// Live reports how many are still held.
func (t *Tracker) Live() int { return t.open }

// ProcessAll handles every item in turn, holding the resource only while that
// item is being handled. Whatever happens inside the loop body, the resource
// is released before the next iteration begins, so no more than one is ever
// held at a time. It returns the number of items handled.
//
// Examples:
//
//	ProcessAll(t, ["a","b","c"]) => 3, with t.Peak() == 1
func ProcessAll(t *Tracker, items []string) int {
	n := 0
	for _, it := range items {
		t.Open()
		// CHANGE CODE BELOW THIS LINE
		defer t.Close()
		// CHANGE CODE ABOVE THIS LINE
		if it == "" {
			continue
		}
		n++
	}
	return n
}
