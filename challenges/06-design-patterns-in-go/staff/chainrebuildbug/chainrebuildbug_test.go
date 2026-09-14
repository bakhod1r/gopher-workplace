package chainrebuildbug

import (
	"testing"
)

func TestFirstClaimWins(t *testing.T) {
	r := New(
		LimitHandler{Route: "cash", Max: 100},
		LimitHandler{Route: "wire", Max: 10_000},
	)

	got, ok := r.Route(Request{Kind: "pay", Amount: 50})
	want := Response{Route: "cash", Charge: 50}
	if !ok || got != want {
		t.Errorf("Route(50) = %+v, %v, want %+v, true", got, ok, want)
	}
}

func TestFallsThroughToALaterHandler(t *testing.T) {
	r := New(
		LimitHandler{Route: "cash", Max: 100},
		LimitHandler{Route: "wire", Max: 10_000},
	)

	got, ok := r.Route(Request{Amount: 5_000})
	want := Response{Route: "wire", Charge: 5_000}
	if !ok || got != want {
		t.Errorf("Route(5000) = %+v, %v, want %+v, true", got, ok, want)
	}
}

func TestUnclaimed(t *testing.T) {
	r := New(LimitHandler{Route: "cash", Max: 100})

	got, ok := r.Route(Request{Amount: 1_000_000})
	if ok || got != (Response{}) {
		t.Errorf("Route(1e6) = %+v, %v, want zero Response, false", got, ok)
	}
}

func TestEmptyRouter(t *testing.T) {
	r := New()

	got, ok := r.Route(Request{Amount: 1})
	if ok || got != (Response{}) {
		t.Errorf("Route on an empty router = %+v, %v, want zero Response, false", got, ok)
	}
	if r.Len() != 0 {
		t.Errorf("Len() = %d, want 0", r.Len())
	}
}

func TestNilHandlersAreDropped(t *testing.T) {
	r := New(nil, LimitHandler{Route: "cash", Max: 100}, nil)

	got, ok := r.Route(Request{Amount: 10})
	want := Response{Route: "cash", Charge: 10}
	if !ok || got != want {
		t.Errorf("Route = %+v, %v, want %+v, true", got, ok, want)
	}
	if got, ok := r.Route(Request{Amount: 900}); ok || got != (Response{}) {
		t.Errorf("Route(900) = %+v, %v, want zero Response, false", got, ok)
	}
}

func TestLaterHandlersDoNotRunAfterAClaim(t *testing.T) {
	var order []string
	trace := func(name string, claim bool) Handler {
		return HandlerFunc(func(req Request) (Response, bool) {
			order = append(order, name)
			return Response{Route: name, Charge: req.Amount}, claim
		})
	}

	r := New(trace("a", false), trace("b", true), trace("c", true))

	got, ok := r.Route(Request{Amount: 10})
	if !ok || got.Route != "b" {
		t.Errorf("Route = %+v, %v, want route b, true", got, ok)
	}
	if len(order) != 2 || order[0] != "a" || order[1] != "b" {
		t.Errorf("handlers run = %v, want [a b]: the walk must stop at the first claim", order)
	}
}

func TestRepeatedRoutingIsStable(t *testing.T) {
	r := New(
		LimitHandler{Route: "cash", Max: 100},
		LimitHandler{Route: "wire", Max: 10_000},
	)

	for range 1000 {
		if got, ok := r.Route(Request{Amount: 50}); !ok || got.Route != "cash" {
			t.Fatalf("Route = %+v, %v, want cash, true", got, ok)
		}
		if got, ok := r.Route(Request{Amount: 5_000}); !ok || got.Route != "wire" {
			t.Fatalf("Route = %+v, %v, want wire, true", got, ok)
		}
	}
}

// router builds an n-rail router whose last rail is the only one that can take
// a large amount, so Route always walks the whole chain.
func router(n int) *Router {
	hs := make([]Handler, n)
	for i := range n - 1 {
		hs[i] = LimitHandler{Route: "small", Max: 10}
	}
	hs[n-1] = LimitHandler{Route: "last", Max: 1_000_000}
	return New(hs...)
}

// TestRoutingCostDoesNotGrowWithTheChain is the graded test. It measures
// allocations per Route call at two chain lengths: the constant part must be
// tiny, and — the real assertion — quadrupling the number of handlers must not
// change it at all.
func TestRoutingCostDoesNotGrowWithTheChain(t *testing.T) {
	const (
		small   = 16
		large   = 64
		ceiling = 1.0 // allocations per Route call, either size
	)

	req := Request{Kind: "pay", Amount: 5_000}

	measure := func(n int) float64 {
		r := router(n)
		if got, ok := r.Route(req); !ok || got.Route != "last" {
			t.Fatalf("Route = %+v, %v, want route last, true", got, ok)
		}
		return testing.AllocsPerRun(2000, func() {
			r.Route(req)
		})
	}

	got16 := measure(small)
	got64 := measure(large)

	if got16 > ceiling || got64 > ceiling {
		t.Errorf("Route allocates %.1f objects on a %d-rail router and %.1f on a %d-rail one, want at most %.1f: the chain is fixed at construction, so routing must not rebuild it",
			got16, small, got64, large, ceiling)
	}
	if got64 > got16 {
		t.Errorf("Route allocates %.1f on %d rails but %.1f on %d rails: per-request cost must not grow with the number of handlers",
			got64, large, got16, small)
	}
}
