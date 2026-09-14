// Package interncap — Gopher Workplace challenge.
package interncap

// Interner hands out one shared string per distinct name, so a stream that
// repeats a small set of names holds each of them once.
//
// Streams are not always small. A label that turns out to carry request ids
// is a new name on every record, and an interner that stores every one of
// them is an unbounded cache. Once max names are held, a new name is returned
// as a fresh string and not stored.
type Interner struct {
	m   map[string]string
	max int
}

// New returns an Interner holding at most max names. max < 1 is treated as 1.
func New(max int) *Interner {
	if max < 1 {
		max = 1
	}
	return &Interner{m: make(map[string]string), max: max}
}

// Len reports how many names are held.
func (in *Interner) Len() int { return len(in.m) }

// Intern returns the shared string for b. A hit allocates nothing.
//
// Examples:
//
//	in := New(2); in.Intern([]byte("a")); in.Intern([]byte("b")); in.Intern([]byte("c")) => "c", Len() == 2
func (in *Interner) Intern(b []byte) string {
	if s, ok := in.m[string(b)]; ok {
		return s
	}
	s := string(b)
	// CHANGE CODE BELOW THIS LINE
	in.m[s] = s
	// CHANGE CODE ABOVE THIS LINE
	return s
}
