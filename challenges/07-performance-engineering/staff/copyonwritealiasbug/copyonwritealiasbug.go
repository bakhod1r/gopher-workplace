// Package copyonwritealiasbug — Gopher Workplace challenge.
package copyonwritealiasbug

// List is an append-only list with copy-on-write snapshots. Taking a
// snapshot is free: it hands out the current backing array and marks the
// list shared. The next mutation is the one that pays for a copy.
type List struct {
	items  []int
	shared bool
	copies int
}

// New builds an empty list with room for n items.
//
// Examples:
//
//	New(4).Len() => 0
func New(n int) *List {
	if n < 0 {
		n = 0
	}
	return &List{items: make([]int, 0, n)}
}

// Len reports how many items the list holds.
func (l *List) Len() int { return len(l.items) }

// Copies reports how many times the list has copied its backing array. A
// lazy copy-on-write list copies at most once per outstanding snapshot.
func (l *List) Copies() int { return l.copies }

// Snapshot returns the current contents. The snapshot must keep reading the
// values that were present when it was taken, whatever the list does next.
//
// Examples:
//
//	l := New(4); l.Append(1); l.Snapshot() => [1]
func (l *List) Snapshot() []int {
	l.shared = true
	return l.items
}

// Append adds a value to the end of the list, copying the backing array
// first if a snapshot is still reading it.
//
// Examples:
//
//	l := New(4); l.Append(1); l.Append(2); l.Len() => 2
func (l *List) Append(v int) {
	needCopy := false
	// CHANGE CODE BELOW THIS LINE
	needCopy = l.shared && cap(l.items) == len(l.items)
	// CHANGE CODE ABOVE THIS LINE
	if needCopy {
		l.items = append([]int(nil), l.items...)
		l.shared = false
		l.copies++
	}
	l.items = append(l.items, v)
}

// Rollback drops the last n items. It only moves the list's own view; a
// snapshot taken before the rollback still sees what it saw.
//
// Examples:
//
//	l := New(4); l.Append(1); l.Append(2); l.Rollback(1); l.Len() => 1
func (l *List) Rollback(n int) {
	if n < 0 {
		n = 0
	}
	l.items = l.items[:max(0, len(l.items)-n)]
}

// At returns the item at index i.
//
// Examples:
//
//	l := New(2); l.Append(7); l.At(0) => 7
func (l *List) At(i int) int { return l.items[i] }
