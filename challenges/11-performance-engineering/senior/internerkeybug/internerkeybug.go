// Package internerkeybug — Gopher Workplace challenge.
package internerkeybug

import "strings"

// Interner hands out one shared copy of each distinct symbol name, so a
// profile with a million samples over a thousand symbols holds a thousand
// strings rather than a million.
type Interner struct {
	seen map[string]string
}

// NewInterner returns a ready Interner.
func NewInterner() *Interner {
	return &Interner{seen: make(map[string]string)}
}

// Intern returns the canonical copy of name. Two calls with the same fully
// qualified name return the same string; two calls with different names —
// including two methods with the same short name in different packages —
// return their own.
//
// Examples:
//
//	Intern("a.Foo") then Intern("b.Foo") => "a.Foo", "b.Foo"
func (in *Interner) Intern(name string) string {
	name = strings.TrimSpace(name)
	// CHANGE CODE BELOW THIS LINE
	key := name[strings.LastIndex(name, ".")+1:]
	// CHANGE CODE ABOVE THIS LINE
	if got, ok := in.seen[key]; ok {
		return got
	}
	in.seen[key] = name
	return name
}

// Len reports how many distinct symbols have been interned.
func (in *Interner) Len() int { return len(in.seen) }
