// Package foldquadraticbug — Gopher Workplace challenge.
package foldquadraticbug

// Folded is one collapsed stack: a stack key and the time folded into it.
type Folded struct {
	Key   string
	Nanos int64
}

// Folder collapses a stream of raw samples into one row per distinct stack
// key, preserving first-seen order. It keeps a key-to-row index precisely so
// that folding a large profile costs one lookup per sample rather than a walk
// over everything folded so far.
type Folder struct {
	rows  []Folded
	index map[string]int

	// Comparisons counts the key comparisons the folder performed. Folding n
	// samples must cost O(n) comparisons, not O(n^2).
	Comparisons int
}

// NewFolder returns an empty folder.
//
// Examples:
//
//	NewFolder().Rows() => []
func NewFolder() *Folder {
	return &Folder{index: make(map[string]int)}
}

// Add folds one sample into the accumulated rows.
//
// Examples:
//
//	f := NewFolder(); f.Add("a;b", 10); f.Rows() => [{a;b 10}]
//	f := NewFolder(); f.Add("a", 10); f.Add("a", 5); f.Rows() => [{a 15}]
//	f := NewFolder(); f.Add("a", 1); f.Add("b", 2); f.Rows() => [{a 1} {b 2}]
func (f *Folder) Add(key string, nanos int64) {
	// CHANGE CODE BELOW THIS LINE
	for i := range f.rows {
		f.Comparisons++
		if f.rows[i].Key == key {
			f.rows[i].Nanos += nanos
			return
		}
	}
	// CHANGE CODE ABOVE THIS LINE
	f.index[key] = len(f.rows)
	f.rows = append(f.rows, Folded{Key: key, Nanos: nanos})
}

// Rows returns the folded rows in first-seen order.
//
// Examples:
//
//	f := NewFolder(); f.Add("a", 1); f.Rows() => [{a 1}]
func (f *Folder) Rows() []Folded { return f.rows }

// Total is the time across every folded row.
//
// Examples:
//
//	f := NewFolder(); f.Add("a", 1); f.Add("b", 2); f.Total() => 3
func (f *Folder) Total() int64 {
	var total int64
	for _, r := range f.rows {
		total += r.Nanos
	}
	return total
}

// FoldAll folds a whole batch and returns the resulting folder.
//
// Examples:
//
//	FoldAll([]Folded{{"a",1},{"a",2}}).Rows() => [{a 3}]
func FoldAll(samples []Folded) *Folder {
	f := NewFolder()
	for _, s := range samples {
		f.Add(s.Key, s.Nanos)
	}
	return f
}
