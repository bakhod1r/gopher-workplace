// Package topnheapbug — Gopher Workplace challenge.
package topnheapbug

// TopN keeps the n largest values seen in a stream. It holds a descending
// slice and trims it back to n after every insert, so its storage is bounded
// by n and the work per insert is bounded by n, whatever the stream length.
type TopN struct {
	n      int
	items  []int
	moves  int64
	pushes int64
}

// NewTopN returns a selector that retains the n largest values. n below 1 is
// treated as 1.
//
// Examples:
//
//	NewTopN(3).Len() => 0
func NewTopN(n int) *TopN {
	if n < 1 {
		n = 1
	}
	return &TopN{n: n, items: make([]int, 0, n+1)}
}

// Len reports how many values are currently retained. It must never exceed n.
func (t *TopN) Len() int { return len(t.items) }

// Moves reports how many slice elements have been shifted to make room for
// inserts. A bounded selector shifts at most n per push; one that retains the
// whole stream shifts a growing number and becomes quadratic.
func (t *TopN) Moves() int64 { return t.moves }

// Pushes reports how many values have been offered.
func (t *TopN) Pushes() int64 { return t.pushes }

// Push offers one value to the selector.
//
// Examples:
//
//	t := NewTopN(2); t.Push(1); t.Push(5); t.Push(3); t.Top() => []int{5, 3}
func (t *TopN) Push(v int) {
	t.pushes++

	i := 0
	for i < len(t.items) && t.items[i] > v {
		i++
	}
	if i >= t.n && len(t.items) >= t.n {
		// Smaller than everything retained, and the selector is full.
		return
	}
	t.items = append(t.items, 0)
	t.moves += int64(len(t.items) - 1 - i)
	copy(t.items[i+1:], t.items[i:])
	t.items[i] = v

	if len(t.items) > t.n {
		// CHANGE CODE BELOW THIS LINE
		t.items = t.items[:len(t.items)]
		// CHANGE CODE ABOVE THIS LINE
	}
}

// PushAll offers a whole batch.
//
// Examples:
//
//	NewTopN(2).PushAll([]int{4, 9, 1, 7}).Top() => []int{9, 7}
func (t *TopN) PushAll(vs []int) *TopN {
	for _, v := range vs {
		t.Push(v)
	}
	return t
}

// Top returns the retained values, largest first, at most n of them.
//
// Examples:
//
//	NewTopN(3).PushAll([]int{1, 2, 3, 4}).Top() => []int{4, 3, 2}
func (t *TopN) Top() []int {
	k := min(t.n, len(t.items))
	return append([]int(nil), t.items[:k]...)
}
