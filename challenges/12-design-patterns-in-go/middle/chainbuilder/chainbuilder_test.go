package chainbuilder

import "testing"

func handlers() []Handler {
	return []Handler{
		KindHandler{Kind: "cash", Reply: "paid in cash"},
		KindHandler{Kind: "card", Reply: "charged"},
		KindHandler{Kind: "wire", Reply: "transferred"},
	}
}

func TestBuildLinksInOrder(t *testing.T) {
	c := Build(handlers())

	if c.Len() != 3 {
		t.Fatalf("Len() = %d, want 3", c.Len())
	}
	if got, ok := c.Handle(Request{Kind: "wire"}); !ok || got != "transferred" {
		t.Errorf("Handle(wire) = %q, %v, want \"transferred\", true", got, ok)
	}
	if got, ok := c.Next().Handle(Request{Kind: "cash"}); ok || got != "" {
		t.Errorf("Handle(cash) from the second link = %q, %v, want \"\", false: earlier links must be behind us", got, ok)
	}
}

func TestBuildEmpty(t *testing.T) {
	if c := Build(nil); c != nil {
		t.Errorf("Build(nil) = %v, want nil", c)
	}
	if c := Build([]Handler{}); c != nil {
		t.Errorf("Build(empty) = %v, want nil", c)
	}
	if c := Build([]Handler{nil, nil}); c != nil {
		t.Errorf("Build(all nil) = %v, want nil", c)
	}
}

func TestNilChainIsUsable(t *testing.T) {
	var c *Link

	if c.Len() != 0 {
		t.Errorf("nil.Len() = %d, want 0", c.Len())
	}
	if c.Next() != nil {
		t.Errorf("nil.Next() = %v, want nil", c.Next())
	}
	if got, ok := c.Handle(Request{Kind: "card"}); ok || got != "" {
		t.Errorf("nil.Handle = %q, %v, want \"\", false", got, ok)
	}
}

func TestBuildDropsNilHandlers(t *testing.T) {
	c := Build([]Handler{nil, KindHandler{Kind: "card", Reply: "charged"}, nil})

	if c.Len() != 1 {
		t.Errorf("Len() = %d, want 1: nil handlers must not become links", c.Len())
	}
	if got, ok := c.Handle(Request{Kind: "card"}); !ok || got != "charged" {
		t.Errorf("Handle(card) = %q, %v, want \"charged\", true", got, ok)
	}
}

func TestHandleStopsAtTheFirstClaim(t *testing.T) {
	var order []string
	trace := func(name string, claim bool) Handler {
		return HandlerFunc(func(Request) (string, bool) {
			order = append(order, name)
			return name, claim
		})
	}
	c := Build([]Handler{trace("a", false), trace("b", true), trace("c", true)})

	got, ok := c.Handle(Request{Kind: "x"})
	if !ok || got != "b" {
		t.Errorf("Handle = %q, %v, want \"b\", true", got, ok)
	}
	if len(order) != 2 || order[0] != "a" || order[1] != "b" {
		t.Errorf("links run = %v, want [a b]: the walk stops at the first claim", order)
	}
}

func TestHandleUnclaimed(t *testing.T) {
	c := Build(handlers())

	if got, ok := c.Handle(Request{Kind: "cheque"}); ok || got != "" {
		t.Errorf("Handle(cheque) = %q, %v, want \"\", false", got, ok)
	}
}

func TestChainIsIndependentOfTheSlice(t *testing.T) {
	hs := handlers()
	c := Build(hs)

	hs[1] = KindHandler{Kind: "card", Reply: "hijacked"}

	if got, _ := c.Handle(Request{Kind: "card"}); got != "charged" {
		t.Errorf("Handle(card) = %q, want \"charged\": the built chain must not alias the slice", got)
	}
}

func TestWalkWithNext(t *testing.T) {
	c := Build(handlers())

	n := 0
	for l := c; l != nil; l = l.Next() {
		n++
	}
	if n != 3 {
		t.Errorf("walked %d links, want 3", n)
	}
	if c.Next().Next().Next() != nil {
		t.Error("the last link's Next() is not nil")
	}
}

func TestBuildIsRepeatable(t *testing.T) {
	hs := handlers()
	a, b := Build(hs), Build(hs)

	if a == b {
		t.Fatal("Build returned the same head twice; each call must build a fresh chain")
	}
	if a.Len() != 3 || b.Len() != 3 {
		t.Errorf("lengths = %d, %d, want 3, 3", a.Len(), b.Len())
	}
}
