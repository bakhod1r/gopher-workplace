// Package internerkeybug — Gopher Workplace challenge.
package internerkeybug

// Interner deduplicates byte slices into shared strings, so a million repeated
// metric names cost one allocation instead of a million.
type Interner struct {
	m map[string]string
}

// New builds an empty interner.
//
// Examples:
//
//	New().Len() => 0
func New() *Interner {
	return &Interner{m: make(map[string]string)}
}

// Intern returns the canonical string for b: the same string value for equal
// inputs, and distinct values for distinct inputs.
//
// Examples:
//
//	in := New(); in.Intern([]byte("a")) => "a"
func (in *Interner) Intern(b []byte) string {
	// CHANGE CODE BELOW THIS LINE
	key := string(b[:min(8, len(b))])
	// CHANGE CODE ABOVE THIS LINE
	if s, ok := in.m[key]; ok {
		return s
	}
	s := string(b)
	in.m[key] = s
	return s
}

// Len reports how many distinct strings have been interned.
func (in *Interner) Len() int { return len(in.m) }

// InternAll interns every input in order.
//
// Examples:
//
//	New().InternAll([][]byte{[]byte("a"), []byte("a")}) => []string{"a", "a"}
func (in *Interner) InternAll(bs [][]byte) []string {
	out := make([]string, 0, len(bs))
	for _, b := range bs {
		out = append(out, in.Intern(b))
	}
	return out
}
