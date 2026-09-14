package strategystatebug

import (
	"slices"
	"testing"
)

func takeN(p *Pool, n int) []string {
	out := make([]string, 0, n)
	for range n {
		out = append(out, p.Next())
	}
	return out
}

func TestRoundRobinRotates(t *testing.T) {
	p := NewPool([]string{"a", "b", "c"}, RoundRobin())
	if got := takeN(p, 5); !slices.Equal(got, []string{"a", "b", "c", "a", "b"}) {
		t.Errorf("got %v, want [a b c a b]", got)
	}
}

func TestEachBalancerStartsAtTheFirstBackend(t *testing.T) {
	p := NewPool([]string{"a", "b"}, RoundRobin())
	_ = takeN(p, 3)

	fresh := NewPool([]string{"a", "b"}, RoundRobin())
	if got := fresh.Next(); got != "a" {
		t.Errorf("fresh pool first pick = %q, want \"a\": a new balancer starts its own rotation", got)
	}
}

func TestTwoPoolsDoNotShareAPosition(t *testing.T) {
	x := NewPool([]string{"x1", "x2"}, RoundRobin())
	y := NewPool([]string{"y1", "y2"}, RoundRobin())

	gotX := []string{x.Next(), x.Next()}
	gotY := []string{y.Next(), y.Next()}

	if !slices.Equal(gotX, []string{"x1", "x2"}) {
		t.Errorf("pool x = %v, want [x1 x2]", gotX)
	}
	if !slices.Equal(gotY, []string{"y1", "y2"}) {
		t.Errorf("pool y = %v, want [y1 y2]: the other pool's traffic advanced this rotation", gotY)
	}
}

func TestInterleavedPoolsAreIndependent(t *testing.T) {
	x := NewPool([]string{"x1", "x2", "x3"}, RoundRobin())
	y := NewPool([]string{"y1", "y2", "y3"}, RoundRobin())

	var gotX, gotY []string
	for range 3 {
		gotX = append(gotX, x.Next())
		gotY = append(gotY, y.Next())
	}

	if !slices.Equal(gotX, []string{"x1", "x2", "x3"}) {
		t.Errorf("pool x = %v, want [x1 x2 x3]", gotX)
	}
	if !slices.Equal(gotY, []string{"y1", "y2", "y3"}) {
		t.Errorf("pool y = %v, want [y1 y2 y3]", gotY)
	}
}

func TestSharedBalancerKeepsOneRotation(t *testing.T) {
	rr := RoundRobin()
	a := NewPool([]string{"a", "b"}, rr)
	b := NewPool([]string{"a", "b"}, rr)

	// Deliberately shared: one balancer value means one rotation.
	if got := []string{a.Next(), b.Next(), a.Next()}; !slices.Equal(got, []string{"a", "b", "a"}) {
		t.Errorf("got %v, want [a b a]", got)
	}
}

func TestEmptyBackends(t *testing.T) {
	if got := NewPool(nil, RoundRobin()).Next(); got != "" {
		t.Errorf("Next() = %q, want \"\"", got)
	}
}

func TestFirst(t *testing.T) {
	p := NewPool([]string{"a", "b"}, First())
	if got := takeN(p, 3); !slices.Equal(got, []string{"a", "a", "a"}) {
		t.Errorf("got %v, want [a a a]", got)
	}
}
