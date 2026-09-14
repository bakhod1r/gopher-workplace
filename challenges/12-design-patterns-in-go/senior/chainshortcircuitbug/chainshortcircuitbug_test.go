package chainshortcircuitbug

import "testing"

func TestFirstClaimWins(t *testing.T) {
	c := New(
		LimitHandler{Route: "cash", Max: 100},
		LimitHandler{Route: "wire", Max: 10_000},
	)

	got, ok := c.Handle(Request{Kind: "pay", Amount: 50})
	want := Response{Route: "cash", Charge: 50}
	if !ok || got != want {
		t.Errorf("Handle(50) = %+v, %v, want %+v, true: the first handler that claims decides", got, ok, want)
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

	c := New(trace("a", false), trace("b", true), trace("c", true))

	got, ok := c.Handle(Request{Amount: 10})
	if !ok || got.Route != "b" {
		t.Errorf("Handle = %+v, %v, want route b, true", got, ok)
	}
	if len(order) != 2 || order[0] != "a" || order[1] != "b" {
		t.Errorf("handlers run = %v, want [a b]: the walk must stop at the first claim", order)
	}
}

func TestAPaymentIsSettledOnce(t *testing.T) {
	charged := 0
	settler := func(route string) Handler {
		return HandlerFunc(func(req Request) (Response, bool) {
			charged += req.Amount
			return Response{Route: route, Charge: req.Amount}, true
		})
	}

	c := New(settler("primary"), settler("backup"))

	if _, ok := c.Handle(Request{Amount: 70}); !ok {
		t.Fatal("Handle did not claim the request")
	}
	if charged != 70 {
		t.Errorf("charged %d, want 70: a claimed payment must not reach a second settler", charged)
	}
}

func TestFallsThroughToALaterHandler(t *testing.T) {
	c := New(
		LimitHandler{Route: "cash", Max: 100},
		LimitHandler{Route: "wire", Max: 10_000},
	)

	got, ok := c.Handle(Request{Amount: 5_000})
	want := Response{Route: "wire", Charge: 5_000}
	if !ok || got != want {
		t.Errorf("Handle(5000) = %+v, %v, want %+v, true", got, ok, want)
	}
}

func TestUnclaimed(t *testing.T) {
	c := New(LimitHandler{Route: "cash", Max: 100})

	got, ok := c.Handle(Request{Amount: 1_000_000})
	if ok || got != (Response{}) {
		t.Errorf("Handle(1e6) = %+v, %v, want zero Response, false", got, ok)
	}
}

func TestEmptyChain(t *testing.T) {
	c := New()

	if got, ok := c.Handle(Request{Amount: 1}); ok || got != (Response{}) {
		t.Errorf("Handle on an empty chain = %+v, %v, want zero Response, false", got, ok)
	}
	if c.Len() != 0 {
		t.Errorf("Len() = %d, want 0", c.Len())
	}
}

func TestNilHandlersAreSkipped(t *testing.T) {
	c := New(nil, LimitHandler{Route: "cash", Max: 100}, nil)

	got, ok := c.Handle(Request{Amount: 10})
	want := Response{Route: "cash", Charge: 10}
	if !ok || got != want {
		t.Errorf("Handle = %+v, %v, want %+v, true", got, ok, want)
	}
}

func TestClaimWithAZeroResponseStillWins(t *testing.T) {
	c := New(
		HandlerFunc(func(Request) (Response, bool) { return Response{}, true }),
		LimitHandler{Route: "wire", Max: 10_000},
	)

	got, ok := c.Handle(Request{Amount: 10})
	if !ok || got != (Response{}) {
		t.Errorf("Handle = %+v, %v, want zero Response, true: the bool decides, not the payload", got, ok)
	}
}
