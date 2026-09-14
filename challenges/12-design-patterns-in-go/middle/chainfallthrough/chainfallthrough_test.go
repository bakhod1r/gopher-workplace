package chainfallthrough

import "testing"

var (
	apiOK    = Response{Status: 200, Body: "api"}
	staticOK = Response{Status: 200, Body: "static"}
)

func handlers() []Handler {
	return []Handler{
		PrefixHandler{Prefix: "/api", Reply: apiOK},
		PrefixHandler{Prefix: "/static", Reply: staticOK},
	}
}

func TestHandleFirstClaimWins(t *testing.T) {
	c := New(handlers(), nil)

	if got := c.Handle(Request{Path: "/api/users"}); got != apiOK {
		t.Errorf("Handle(/api/users) = %+v, want %+v", got, apiOK)
	}
	if got := c.Handle(Request{Path: "/static/logo.png"}); got != staticOK {
		t.Errorf("Handle(/static/logo.png) = %+v, want %+v", got, staticOK)
	}
}

func TestUnhandledReachesTheDefaultTerminal(t *testing.T) {
	c := New(handlers(), nil)

	if got := c.Handle(Request{Path: "/nope"}); got != NotFound {
		t.Errorf("Handle(/nope) = %+v, want %+v", got, NotFound)
	}
}

func TestEmptyChainReachesTheTerminal(t *testing.T) {
	term := Response{Status: 501, Body: "terminal"}
	c := New(nil, HandlerFunc(func(Request) (Response, bool) { return term, true }))

	if got := c.Handle(Request{Path: "/anything"}); got != term {
		t.Errorf("Handle on an empty chain = %+v, want %+v", got, term)
	}
	if c.Len() != 0 {
		t.Errorf("Len() = %d, want 0", c.Len())
	}
}

func TestTerminalRunsOnlyWhenNobodyClaims(t *testing.T) {
	calls := 0
	term := Response{Status: 500, Body: "terminal"}
	c := New(handlers(), HandlerFunc(func(Request) (Response, bool) {
		calls++
		return term, true
	}))

	c.Handle(Request{Path: "/api/x"})
	if calls != 0 {
		t.Errorf("terminal ran %d times for a claimed request, want 0", calls)
	}

	if got := c.Handle(Request{Path: "/other"}); got != term {
		t.Errorf("Handle(/other) = %+v, want %+v", got, term)
	}
	if calls != 1 {
		t.Errorf("terminal ran %d times for one unclaimed request, want 1", calls)
	}
}

func TestTerminalAnswersEvenWhenItDeclines(t *testing.T) {
	term := Response{Status: 418, Body: "teapot"}
	c := New(handlers(), HandlerFunc(func(Request) (Response, bool) { return term, false }))

	if got := c.Handle(Request{Path: "/other"}); got != term {
		t.Errorf("Handle(/other) = %+v, want %+v: the terminal handler always answers", got, term)
	}
}

func TestHandlersAfterTheWinnerDoNotRun(t *testing.T) {
	var order []string
	trace := func(name string, claim bool) Handler {
		return HandlerFunc(func(Request) (Response, bool) {
			order = append(order, name)
			return Response{Status: 200, Body: name}, claim
		})
	}
	c := New([]Handler{trace("a", false), trace("b", true), trace("c", true)}, nil)

	if got := c.Handle(Request{Path: "/x"}); got.Body != "b" {
		t.Errorf("Handle = %+v, want the response of b", got)
	}
	if len(order) != 2 || order[0] != "a" || order[1] != "b" {
		t.Errorf("handlers run = %v, want [a b]: the walk stops at the first claim", order)
	}
}

func TestNilHandlersAreSkipped(t *testing.T) {
	c := New([]Handler{nil, PrefixHandler{Prefix: "/api", Reply: apiOK}, nil}, nil)

	if got := c.Handle(Request{Path: "/api/x"}); got != apiOK {
		t.Errorf("Handle = %+v, want %+v", got, apiOK)
	}
	if got := c.Handle(Request{Path: "/x"}); got != NotFound {
		t.Errorf("Handle = %+v, want %+v", got, NotFound)
	}
}

func TestNewCopiesTheHandlers(t *testing.T) {
	hs := handlers()
	c := New(hs, nil)

	hs[0] = PrefixHandler{Prefix: "/api", Reply: Response{Status: 500, Body: "hijacked"}}

	if got := c.Handle(Request{Path: "/api/x"}); got != apiOK {
		t.Errorf("Handle = %+v, want %+v: New must copy the handler slice", got, apiOK)
	}
	if c.Len() != 2 {
		t.Errorf("Len() = %d, want 2", c.Len())
	}
}
