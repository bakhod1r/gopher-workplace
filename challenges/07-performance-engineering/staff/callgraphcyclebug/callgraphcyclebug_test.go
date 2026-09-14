package callgraphcyclebug

import (
	"errors"
	"strconv"
	"testing"
)

func TestCumulativeOverAChain(t *testing.T) {
	g := New()
	g.Add("main", 5, "work")
	g.Add("work", 7)
	got, err := g.Cumulative("main")
	if err != nil {
		t.Fatalf("Cumulative returned %v", err)
	}
	if got != 12 {
		t.Errorf("Cumulative = %d, want 12", got)
	}
	if _, err := g.Cumulative("nope"); err != nil {
		t.Fatalf("Cumulative on an unknown root returned %v", err)
	}
}

func TestCumulativeOverACycleThroughTheRoot(t *testing.T) {
	g := New()
	g.Add("main", 3, "a")
	g.Add("a", 4, "main")
	got, err := g.Cumulative("main")
	if err != nil {
		t.Fatalf("Cumulative returned %v", err)
	}
	if got != 7 {
		t.Errorf("Cumulative = %d, want 7", got)
	}
}

func TestCumulativeCountsSharedCalleesOnce(t *testing.T) {
	g := New()
	g.Add("main", 1, "a", "b")
	g.Add("a", 2, "d")
	g.Add("b", 2, "d")
	g.Add("d", 4)
	got, err := g.Cumulative("main")
	if err != nil {
		t.Fatalf("Cumulative returned %v", err)
	}
	if got != 9 {
		t.Errorf("Cumulative = %d, want 9 — the shared callee was charged more than once", got)
	}
	n, err := g.Reachable("main")
	if err != nil {
		t.Fatalf("Reachable returned %v", err)
	}
	if n != 4 {
		t.Errorf("Reachable = %d, want 4", n)
	}
}

func TestCycleAwayFromTheRootTerminates(t *testing.T) {
	g := New()
	g.Add("main", 1, "a")
	g.Add("a", 2, "b")
	g.Add("b", 3, "a")
	got, err := g.Cumulative("main")
	if err != nil {
		t.Fatalf("Cumulative returned %v — a mutually recursive pair was walked forever", err)
	}
	if got != 6 {
		t.Errorf("Cumulative = %d, want 6", got)
	}
}

func TestReachableOverAMutualRecursion(t *testing.T) {
	g := New()
	g.Add("main", 1, "ping")
	g.Add("ping", 1, "pong")
	g.Add("pong", 1, "ping")
	n, err := g.Reachable("main")
	if errors.Is(err, ErrStepLimit) {
		t.Fatalf("Reachable hit the step limit — ping/pong were expanded over and over")
	}
	if err != nil {
		t.Fatalf("Reachable returned %v", err)
	}
	if n != 3 {
		t.Errorf("Reachable = %d, want 3", n)
	}
}

func TestCumulativeAtScaleOverChainedDiamonds(t *testing.T) {
	const levels = 5_000
	g := New()
	for i := 0; i < levels; i++ {
		a := "a" + strconv.Itoa(i)
		next := "a" + strconv.Itoa(i+1)
		g.Add(a, 1, "b"+strconv.Itoa(i), "c"+strconv.Itoa(i))
		g.Add("b"+strconv.Itoa(i), 1, next)
		g.Add("c"+strconv.Itoa(i), 1, next)
	}
	g.Add("a"+strconv.Itoa(levels), 1)

	got, err := g.Cumulative("a0")
	if errors.Is(err, ErrStepLimit) {
		t.Fatalf("Cumulative over %d chained diamonds hit the step limit — shared nodes are re-expanded, so the walk is exponential", levels)
	}
	if err != nil {
		t.Fatalf("Cumulative returned %v", err)
	}
	if want := int64(3*levels + 1); got != want {
		t.Errorf("Cumulative = %d, want %d", got, want)
	}
}
