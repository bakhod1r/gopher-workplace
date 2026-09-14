// Package iterresumebug — Gopher Workplace challenge.
package iterresumebug

import "iter"

// Feed holds an ordered list of items. The zero Feed is ready to use.
type Feed struct {
	items []string
}

// Add appends an item.
func (f *Feed) Add(item string) { f.items = append(f.items, item) }

// All returns an iterator over the items, oldest first.
//
// The returned iter.Seq is a *sequence*, not a cursor: every range over it starts
// from the first item, and two ranges may be in flight at the same time without
// interfering. Ranging it, breaking out, and ranging it again therefore replays
// the whole feed.
//
// Examples:
//
//	seq := f.All()
//	for it := range seq { ... }  // every item
//	for it := range seq { ... }  // every item, again
func (f *Feed) All() iter.Seq[string] {
	// CHANGE CODE BELOW THIS LINE
	i := 0
	return func(yield func(string) bool) {
		for ; i < len(f.items); i++ {
			if !yield(f.items[i]) {
				return
			}
		}
	}
	// CHANGE CODE ABOVE THIS LINE
}

// Count reports how many items seq yields.
func Count(seq iter.Seq[string]) int {
	n := 0
	for range seq {
		n++
	}
	return n
}

// Contains reports whether seq yields want. It stops at the first match, and it
// leaves seq usable for the next caller.
func Contains(seq iter.Seq[string], want string) bool {
	for it := range seq {
		if it == want {
			return true
		}
	}
	return false
}
