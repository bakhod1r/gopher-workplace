package callgraphcyclebug

import (
	"strconv"
	"testing"
	"time"
)

func TestCumOverAChain(t *testing.T) {
	g := Graph{
		Flat:  map[string]int64{"a": 1, "b": 2, "c": 4},
		Calls: map[string][]string{"a": {"b"}, "b": {"c"}},
	}
	if got := g.Cum("a"); got != 7 {
		t.Errorf("Cum = %d, want 7", got)
	}
}

func TestCumCountsASharedCalleeOnce(t *testing.T) {
	g := Graph{
		Flat:  map[string]int64{"a": 1, "b": 2, "c": 4},
		Calls: map[string][]string{"a": {"b", "c"}, "b": {"c"}},
	}
	if got := g.Cum("a"); got != 7 {
		t.Errorf("Cum = %d, want 7 — c is reached by two paths but its cost is one cost", got)
	}
}

func TestCumOverRecursion(t *testing.T) {
	g := Graph{
		Flat:  map[string]int64{"a": 5},
		Calls: map[string][]string{"a": {"a"}},
	}
	if got := g.Cum("a"); got != 5 {
		t.Errorf("Cum = %d, want 5 — a recursive function is still one function", got)
	}
}

func TestCumOverAMutualCycle(t *testing.T) {
	g := Graph{
		Flat:  map[string]int64{"a": 1, "b": 2},
		Calls: map[string][]string{"a": {"b"}, "b": {"a"}},
	}
	if got := g.Cum("a"); got != 3 {
		t.Errorf("Cum = %d, want 3", got)
	}
}

func TestCumOfALeaf(t *testing.T) {
	g := Graph{Flat: map[string]int64{"a": 9}}
	if got := g.Cum("a"); got != 9 {
		t.Errorf("Cum = %d, want 9", got)
	}
}

func TestCumOfAnUnknownRoot(t *testing.T) {
	g := Graph{Flat: map[string]int64{"a": 9}}
	if got := g.Cum("zz"); got != 0 {
		t.Errorf("Cum = %d, want 0", got)
	}
}

func TestCumScalesOverADenseGraph(t *testing.T) {
	const n = 50000
	g := Graph{
		Flat:  make(map[string]int64, n),
		Calls: make(map[string][]string, n),
	}
	var want int64
	for i := 0; i < n; i++ {
		name := strconv.Itoa(i)
		g.Flat[name] = 1
		want++
		if i+1 < n {
			g.Calls[name] = []string{strconv.Itoa(i + 1), "0"}
		}
	}
	done := make(chan int64, 1)
	go func() { done <- g.Cum("0") }()
	select {
	case got := <-done:
		if got != want {
			t.Fatalf("Cum = %d, want %d — every function's cost belongs to the total once, however many edges reach it", got, want)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("Cum did not finish %d nodes in 3s — the walk must be linear in the edges", n)
	}
}
