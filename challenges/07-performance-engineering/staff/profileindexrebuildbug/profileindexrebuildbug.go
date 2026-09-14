// Package profileindexrebuildbug — Gopher Workplace challenge.
package profileindexrebuildbug

// Index maps a profile symbol name to its position in the symbol table.
// Symbols arrive one at a time during a bulk load, so Insert has to keep the
// lookup map current incrementally — the load is the hot path.
type Index struct {
	names []string
	pos   map[string]int

	// Steps counts the map writes performed while maintaining the index.
	// A healthy index does a constant amount of work per Insert.
	Steps int
}

// NewIndex builds an empty index.
//
// Examples:
//
//	NewIndex().Len() => 0
func NewIndex() *Index {
	return &Index{pos: make(map[string]int)}
}

// Len reports how many symbols the index holds.
func (ix *Index) Len() int { return len(ix.names) }

// Insert appends a symbol and makes it findable. A name already present keeps
// its original position.
//
// Examples:
//
//	ix.Insert("main"); ix.Lookup("main") => 0, true
//	ix.Insert("a"); ix.Insert("b"); ix.Lookup("b") => 1, true
func (ix *Index) Insert(name string) {
	if _, ok := ix.pos[name]; ok {
		return
	}
	ix.names = append(ix.names, name)
	// CHANGE CODE BELOW THIS LINE
	ix.pos = make(map[string]int, len(ix.names))
	for i, n := range ix.names {
		ix.Steps++
		ix.pos[n] = i
	}
	// CHANGE CODE ABOVE THIS LINE
}

// Lookup returns the position of a symbol and whether it is known.
//
// Examples:
//
//	NewIndex().Lookup("nope") => 0, false
func (ix *Index) Lookup(name string) (int, bool) {
	i, ok := ix.pos[name]
	return i, ok
}

// LoadAll inserts a whole symbol table in order and returns the index.
//
// Examples:
//
//	LoadAll([]string{"a", "b"}).Len() => 2
func LoadAll(names []string) *Index {
	ix := NewIndex()
	for _, n := range names {
		ix.Insert(n)
	}
	return ix
}
