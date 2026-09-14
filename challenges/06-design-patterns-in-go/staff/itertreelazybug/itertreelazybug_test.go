package itertreelazybug

import (
	"slices"
	"testing"
)

var sink int

// balanced returns a tree holding the keys 0, 2, 4, ... 2*(n-1), inserted so the
// tree stays balanced (depth ~ log2(n)).
func balanced(n int) *Tree {
	t := &Tree{}
	var insert func(lo, hi int)
	insert = func(lo, hi int) {
		if lo > hi {
			return
		}
		mid := (lo + hi) / 2
		t.Insert(2 * mid)
		insert(lo, mid-1)
		insert(mid+1, hi)
	}
	insert(0, n-1)
	return t
}

func TestAllYieldsAscending(t *testing.T) {
	tr := balanced(64)
	var got []int
	for k := range tr.All() {
		got = append(got, k)
	}
	want := make([]int, 64)
	for i := range want {
		want[i] = 2 * i
	}
	if !slices.Equal(got, want) {
		t.Errorf("All yielded %v, want ascending %v", got, want)
	}
}

func TestEmptyTree(t *testing.T) {
	var tr Tree
	n := 0
	for range tr.All() {
		n++
	}
	if n != 0 {
		t.Errorf("an empty tree yielded %d keys, want 0", n)
	}
}

func TestAllIsRestartable(t *testing.T) {
	tr := balanced(32)
	first, second := 0, 0
	for range tr.All() {
		first++
	}
	for range tr.All() {
		second++
	}
	if first != 32 || second != 32 {
		t.Errorf("ranged the same tree twice: %d then %d keys, want 32 both times", first, second)
	}
}

func TestFirstAbove(t *testing.T) {
	tr := balanced(16)
	if got, ok := tr.FirstAbove(5); got != 6 || !ok {
		t.Errorf("FirstAbove(5) = %d, %v, want 6, true", got, ok)
	}
	if got, ok := tr.FirstAbove(1000); ok {
		t.Errorf("FirstAbove(1000) = %d, %v, want 0, false", got, ok)
	}
}

// TestBreakVisitsOnlyThePathTaken is the laziness assertion: stopping on the
// first key must not have cost a walk of the whole tree.
func TestBreakVisitsOnlyThePathTaken(t *testing.T) {
	for _, n := range []int{1000, 4000} {
		tr := balanced(n)
		tr.ResetVisits()

		for range tr.All() {
			break
		}

		if got := tr.Visits(); got > 32 {
			t.Errorf("a %d-node tree visited %d nodes to produce one key, want at most 32: All must walk as the consumer pulls, not materialise the traversal up front",
				n, got)
		}
	}
}

// TestFirstAboveIsLazy checks the same property through a real consumer.
func TestFirstAboveIsLazy(t *testing.T) {
	tr := balanced(4000)
	tr.ResetVisits()

	if got, ok := tr.FirstAbove(-1); got != 0 || !ok {
		t.Fatalf("FirstAbove(-1) = %d, %v, want 0, true", got, ok)
	}
	if got := tr.Visits(); got > 32 {
		t.Errorf("FirstAbove visited %d nodes to find the smallest key of a 4000-node tree, want at most 32", got)
	}
}

// TestAllAllocatesIndependentlyOfTreeSize is the dial. A lazy walk pays a flat,
// small cost; a walk that builds the whole traversal first pays per node, so its
// cost at 4000 nodes is four times its cost at 1000.
func TestAllAllocatesIndependentlyOfTreeSize(t *testing.T) {
	const ceiling = 8

	measure := func(n int) float64 {
		tr := balanced(n)
		return testing.AllocsPerRun(50, func() {
			for k := range tr.All() {
				sink = k
				break
			}
		})
	}

	small, large := measure(1000), measure(4000)

	if small > ceiling {
		t.Errorf("ranging one key of a 1000-node tree allocated %.0f times, want at most %d", small, ceiling)
	}
	if large > ceiling {
		t.Errorf("ranging one key of a 4000-node tree allocated %.0f times, want at most %d: the cost of All must not grow with the tree",
			large, ceiling)
	}
	if large > small+2 {
		t.Errorf("allocations grew from %.0f at 1000 nodes to %.0f at 4000 nodes: All materialises the traversal instead of walking it lazily",
			small, large)
	}
}

func BenchmarkFirstAbove(b *testing.B) {
	tr := balanced(4000)
	b.ReportAllocs()
	for b.Loop() {
		sink, _ = tr.FirstAbove(-1)
	}
}
