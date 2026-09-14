package chainnextnilbug

import "testing"

// call invokes h.Handle and turns a panic — or a nil head — into a readable
// diagnostic instead of taking the whole test binary down.
func call(t *testing.T, h Handler, req Request) (resp Response, ok bool) {
	t.Helper()

	if h == nil {
		t.Fatalf("Build returned a nil Handler: an empty chain must still be safe to call")
	}

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Handle(%+v) panicked (%v): the walk ran off the end of the chain instead of reporting that nobody claimed the request", req, r)
		}
	}()

	return h.Handle(req)
}

func TestUnclaimedRequestReportsFalse(t *testing.T) {
	c := Build(
		LimitHandler{Route: "cash", Max: 100},
		LimitHandler{Route: "card", Max: 10_000},
	)

	got, ok := call(t, c, Request{Kind: "pay", Amount: 1_000_000})
	if ok || got != (Response{}) {
		t.Errorf("Handle(1e6) = %+v, %v, want zero Response, false", got, ok)
	}
}

func TestEmptyChainClaimsNothing(t *testing.T) {
	c := Build()

	got, ok := call(t, c, Request{Kind: "pay", Amount: 5})
	if ok || got != (Response{}) {
		t.Errorf("Build().Handle = %+v, %v, want zero Response, false", got, ok)
	}
}

func TestChainOfNilHandlersOnly(t *testing.T) {
	c := Build(nil, nil)

	got, ok := call(t, c, Request{Amount: 5})
	if ok || got != (Response{}) {
		t.Errorf("Handle on an all-nil chain = %+v, %v, want zero Response, false", got, ok)
	}
}

func TestFirstClaimWins(t *testing.T) {
	c := Build(
		LimitHandler{Route: "cash", Max: 100},
		LimitHandler{Route: "wire", Max: 10_000},
	)

	got, ok := call(t, c, Request{Kind: "pay", Amount: 50})
	want := Response{Route: "cash", Charge: 50}
	if !ok || got != want {
		t.Errorf("Handle(50) = %+v, %v, want %+v, true", got, ok, want)
	}
}

func TestFallsThroughToALaterHandler(t *testing.T) {
	c := Build(
		LimitHandler{Route: "cash", Max: 100},
		LimitHandler{Route: "wire", Max: 10_000},
	)

	got, ok := call(t, c, Request{Amount: 5_000})
	want := Response{Route: "wire", Charge: 5_000}
	if !ok || got != want {
		t.Errorf("Handle(5000) = %+v, %v, want %+v, true", got, ok, want)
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

	c := Build(trace("a", false), trace("b", true), trace("c", true))

	got, ok := call(t, c, Request{Amount: 10})
	if !ok || got.Route != "b" {
		t.Errorf("Handle = %+v, %v, want route b, true", got, ok)
	}
	if len(order) != 2 || order[0] != "a" || order[1] != "b" {
		t.Errorf("handlers run = %v, want [a b]: the walk must stop at the first claim", order)
	}
}

func TestNilHandlersAreDropped(t *testing.T) {
	c := Build(nil, LimitHandler{Route: "cash", Max: 100}, nil)

	got, ok := call(t, c, Request{Amount: 10})
	want := Response{Route: "cash", Charge: 10}
	if !ok || got != want {
		t.Errorf("Handle = %+v, %v, want %+v, true", got, ok, want)
	}

	if got, ok := call(t, c, Request{Amount: 900}); ok || got != (Response{}) {
		t.Errorf("Handle(900) = %+v, %v, want zero Response, false", got, ok)
	}
}

func TestClaimWithAZeroResponseStillWins(t *testing.T) {
	c := Build(
		HandlerFunc(func(Request) (Response, bool) { return Response{}, true }),
		LimitHandler{Route: "wire", Max: 10_000},
	)

	got, ok := call(t, c, Request{Amount: 10})
	if !ok || got != (Response{}) {
		t.Errorf("Handle = %+v, %v, want zero Response, true: the bool decides, not the payload", got, ok)
	}
}

func TestEveryHandlerDeclinesInOrder(t *testing.T) {
	var order []string
	decline := func(name string) Handler {
		return HandlerFunc(func(Request) (Response, bool) {
			order = append(order, name)
			return Response{}, false
		})
	}

	c := Build(decline("a"), decline("b"), decline("c"))

	got, ok := call(t, c, Request{Amount: 1})
	if ok || got != (Response{}) {
		t.Errorf("Handle = %+v, %v, want zero Response, false", got, ok)
	}
	if len(order) != 3 || order[0] != "a" || order[2] != "c" {
		t.Errorf("handlers run = %v, want [a b c]", order)
	}
}
