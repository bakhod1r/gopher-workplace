// Package profileindexrebuildbug — Gopher Workplace challenge.
package profileindexrebuildbug

// Row is one aggregated profile row.
type Row struct {
	Name string
	Flat int64
}

// Index holds profile rows and answers lookups by symbol name. Captures carry
// hundreds of thousands of rows and the renderer looks up every one of them,
// so a lookup must cost a map probe, not a scan.
type Index struct {
	rows   []Row
	byName map[string]int
	stale  bool

	// Rebuilds counts how many times the name index has been built. The
	// renderer's cost is dominated by this number: one build per lookup is a
	// quadratic report.
	Rebuilds int
}

// NewIndex returns an empty index.
func NewIndex() *Index { return &Index{stale: true} }

// Add appends a row and marks the name index stale.
func (ix *Index) Add(r Row) {
	ix.rows = append(ix.rows, r)
	ix.stale = true
}

// Len reports how many rows the index holds.
func (ix *Index) Len() int { return len(ix.rows) }

// build materialises the name index over the current rows.
func (ix *Index) build() {
	ix.byName = make(map[string]int, len(ix.rows))
	for i, r := range ix.rows {
		ix.byName[r.Name] = i
	}
	ix.stale = false
	ix.Rebuilds++
}

// Lookup reports the flat value recorded for name. The index must be rebuilt
// only when the rows have changed since the last build.
//
// Examples:
//
//	Add({a 1}); Lookup("a") => 1, true
func (ix *Index) Lookup(name string) (int64, bool) {
	// CHANGE CODE BELOW THIS LINE
	ix.build()
	// CHANGE CODE ABOVE THIS LINE
	i, ok := ix.byName[name]
	if !ok {
		return 0, false
	}
	return ix.rows[i].Flat, true
}
