// Package mapkeyallocbug — Gopher Workplace challenge.
package mapkeyallocbug

// Table maps symbol names to their index in a profile, and remembers the names
// it did not recognise so the capture can report them. Lookups happen once per
// sample — millions of times per capture — with the name arriving as bytes
// from the decoder, so a lookup that hits must not allocate.
type Table struct {
	idx     map[string]int
	unknown map[string]struct{}
}

// NewTable builds a Table over the given names.
func NewTable(names []string) *Table {
	t := &Table{idx: make(map[string]int, len(names)), unknown: make(map[string]struct{})}
	for i, n := range names {
		t.idx[n] = i
	}
	return t
}

// Lookup returns the index of the symbol named by name, and whether it is
// known. An unknown name is recorded in the unknown set. name is a view into
// the decoder's buffer: Lookup must not retain it, and a lookup that hits must
// not allocate.
//
// Examples:
//
//	NewTable(["a","b"]).Lookup([]byte("b")) => 1, true
func (t *Table) Lookup(name []byte) (int, bool) {
	// CHANGE CODE BELOW THIS LINE
	key := string(name)
	i, ok := t.idx[key]
	if !ok {
		t.unknown[key] = struct{}{}
	}
	// CHANGE CODE ABOVE THIS LINE
	return i, ok
}

// Unknown reports how many distinct unrecognised names have been seen.
func (t *Table) Unknown() int { return len(t.unknown) }
