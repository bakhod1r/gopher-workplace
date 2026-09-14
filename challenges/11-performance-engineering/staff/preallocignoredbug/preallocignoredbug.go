// Package preallocignoredbug — Gopher Workplace challenge.
package preallocignoredbug

// Entry is one profile row.
type Entry struct {
	Name  string
	Value int64
}

// Names returns the entries' names in order. The output slice is sized up
// front, so the whole call performs exactly one allocation however many
// entries there are.
//
// Examples:
//
//	Names([{a 1} {b 2}]) => ["a" "b"]
func Names(entries []Entry) []string {
	// CHANGE CODE BELOW THIS LINE
	out := make([]string, len(entries))
	// CHANGE CODE ABOVE THIS LINE
	for _, e := range entries {
		out = append(out, e.Name)
	}
	return out
}
