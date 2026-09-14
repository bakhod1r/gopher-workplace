package chainhandlers

import "testing"

func handlers() []Handler {
	return []Handler{
		KindHandler{Kind: "cash", Reply: "paid in cash"},
		KindHandler{Kind: "card", Reply: "charged"},
		KindHandler{Kind: "wire", Reply: "transferred"},
	}
}

func TestChainFirstMatchWins(t *testing.T) {
	got, ok := Chain(handlers(), Request{Kind: "card", Amount: 10})
	if !ok || got != "charged" {
		t.Errorf("Chain(card) = %q, %v, want \"charged\", true", got, ok)
	}
}

func TestChainNoHandlerClaims(t *testing.T) {
	got, ok := Chain(handlers(), Request{Kind: "cheque"})
	if ok || got != "" {
		t.Errorf("Chain(cheque) = %q, %v, want \"\", false", got, ok)
	}
}

func TestChainEmpty(t *testing.T) {
	got, ok := Chain(nil, Request{Kind: "card"})
	if ok || got != "" {
		t.Errorf("Chain(nil) = %q, %v, want \"\", false", got, ok)
	}
}

func TestChainStopsAtTheFirstClaim(t *testing.T) {
	var calls []string
	trace := func(name, reply string, claim bool) Handler {
		return HandlerFunc(func(Request) (string, bool) {
			calls = append(calls, name)
			return reply, claim
		})
	}

	hs := []Handler{
		trace("a", "", false),
		trace("b", "from b", true),
		trace("c", "from c", true),
	}

	got, ok := Chain(hs, Request{Kind: "x"})
	if !ok || got != "from b" {
		t.Errorf("Chain = %q, %v, want \"from b\", true", got, ok)
	}
	if len(calls) != 2 || calls[0] != "a" || calls[1] != "b" {
		t.Errorf("handlers called = %v, want [a b]: the chain must stop once a handler claims the request", calls)
	}
}

func TestChainSkipsNilHandlers(t *testing.T) {
	hs := []Handler{nil, KindHandler{Kind: "card", Reply: "charged"}, nil}

	got, ok := Chain(hs, Request{Kind: "card"})
	if !ok || got != "charged" {
		t.Errorf("Chain with nil links = %q, %v, want \"charged\", true", got, ok)
	}
	if _, ok := Chain(hs, Request{Kind: "cash"}); ok {
		t.Error("Chain(cash) claimed the request, want false")
	}
}

func TestChainClaimedEmptyReplyStillWins(t *testing.T) {
	hs := []Handler{
		HandlerFunc(func(Request) (string, bool) { return "", true }),
		KindHandler{Kind: "card", Reply: "charged"},
	}
	got, ok := Chain(hs, Request{Kind: "card"})
	if !ok || got != "" {
		t.Errorf("Chain = %q, %v, want \"\", true: the bool decides, not the string", got, ok)
	}
}

func TestFirst(t *testing.T) {
	hs := handlers()
	cases := []struct {
		kind string
		want int
	}{
		{"cash", 0},
		{"card", 1},
		{"wire", 2},
		{"cheque", -1},
	}
	for _, c := range cases {
		if got := First(hs, Request{Kind: c.kind}); got != c.want {
			t.Errorf("First(%q) = %d, want %d", c.kind, got, c.want)
		}
	}
	if got := First(nil, Request{Kind: "cash"}); got != -1 {
		t.Errorf("First(nil) = %d, want -1", got)
	}
	if got := First([]Handler{nil, KindHandler{Kind: "cash", Reply: "ok"}}, Request{Kind: "cash"}); got != 1 {
		t.Errorf("First with a nil link = %d, want 1", got)
	}
}
