package cumcyclecountbug

import (
	"testing"
	"time"
)

func TestCumOfLeaf(t *testing.T) {
	if got := Cum(&Node{Name: "leaf", Flat: 3}); got != 3 {
		t.Errorf("Cum = %d, want 3", got)
	}
}

func TestCumOfNil(t *testing.T) {
	if got := Cum(nil); got != 0 {
		t.Errorf("Cum(nil) = %d, want 0", got)
	}
}

func TestCumCountsEachFrameOnce(t *testing.T) {
	root := &Node{Name: "root", Flat: 1, Children: []*Node{
		{Name: "a", Flat: 2, Children: []*Node{{Name: "c", Flat: 4}}},
		{Name: "b", Flat: 8},
	}}
	if got := Cum(root); got != 15 {
		t.Errorf("Cum = %d, want 15 — every Flat in the tree counts exactly once", got)
	}
}

func TestCumOfChildlessMiddleFrame(t *testing.T) {
	child := &Node{Name: "a", Flat: 2}
	root := &Node{Name: "root", Flat: 1, Children: []*Node{child}}
	if got := Cum(child); got != 2 {
		t.Errorf("Cum(child) = %d, want 2", got)
	}
	if got := Cum(root); got != 3 {
		t.Errorf("Cum(root) = %d, want 3", got)
	}
}

func TestSelfShare(t *testing.T) {
	root := &Node{Name: "root", Flat: 25, Children: []*Node{{Name: "a", Flat: 75}}}
	if got := Self(root); got != 25 {
		t.Errorf("Self = %d, want 25", got)
	}
}

func TestCumMatchesFlatSumOnALargeTree(t *testing.T) {
	const nodes = 200000
	all := make([]*Node, nodes)
	var want int64
	for i := range all {
		all[i] = &Node{Name: "f", Flat: int64(i % 7)}
		want += int64(i % 7)
	}
	for i := 1; i < nodes; i++ {
		p := all[(i-1)/2]
		p.Children = append(p.Children, all[i])
	}
	done := make(chan int64, 1)
	go func() { done <- Cum(all[0]) }()
	select {
	case got := <-done:
		if got != want {
			t.Errorf("Cum = %d, want %d — the root total must equal the sum of every Flat", got, want)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("Cum did not finish a %d-node tree in 3s", nodes)
	}
}

func TestCumAllocatesNothing(t *testing.T) {
	root := &Node{Name: "root", Flat: 1, Children: []*Node{
		{Name: "a", Flat: 2, Children: []*Node{{Name: "c", Flat: 4}}},
		{Name: "b", Flat: 8},
	}}
	if got := testing.AllocsPerRun(50, func() { Cum(root) }); got != 0 {
		t.Errorf("AllocsPerRun = %v, want 0 — walking the tree must not build anything", got)
	}
}
