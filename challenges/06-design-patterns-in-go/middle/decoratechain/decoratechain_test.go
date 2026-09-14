package decoratechain

import (
	"slices"
	"testing"
)

func TestTag(t *testing.T) {
	if got := Tag("a")(Echo)("x"); got != "<a>x</a>" {
		t.Errorf("got %q, want \"<a>x</a>\"", got)
	}
}

func TestUpper(t *testing.T) {
	if got := Upper()(Echo)("hi"); got != "HI" {
		t.Errorf("got %q, want \"HI\"", got)
	}
}

func TestChainOrderIsOutermostFirst(t *testing.T) {
	if got := Chain(Tag("a"), Tag("b"))(Echo)("x"); got != "<a><b>x</b></a>" {
		t.Errorf("got %q, want \"<a><b>x</b></a>\"", got)
	}
}

func TestChainMixed(t *testing.T) {
	if got := Chain(Upper(), Tag("b"))(Echo)("x"); got != "<B>X</B>" {
		t.Errorf("got %q, want \"<B>X</B>\" (Upper is outermost, so it sees the tag)", got)
	}
	if got := Chain(Tag("b"), Upper())(Echo)("x"); got != "<b>X</b>" {
		t.Errorf("got %q, want \"<b>X</b>\"", got)
	}
}

func TestChainCallOrder(t *testing.T) {
	var log []string
	h := Chain(Trace(&log, "one"), Trace(&log, "two"))(Echo)
	_ = h("x")

	want := []string{"one", "two", "two:done", "one:done"}
	if !slices.Equal(log, want) {
		t.Errorf("log = %v, want %v", log, want)
	}
}

func TestChainEmpty(t *testing.T) {
	mw := Chain()
	if mw == nil {
		t.Fatal("Chain() = nil, want a usable middleware")
	}
	if got := mw(Shout)(" x "); got != "x!" {
		t.Errorf("got %q, want \"x!\"", got)
	}
}

func TestChainSkipsNil(t *testing.T) {
	if got := Chain(nil, Tag("a"), nil)(Echo)("x"); got != "<a>x</a>" {
		t.Errorf("got %q, want \"<a>x</a>\"", got)
	}
}

func TestShortCircuitStopsTheChain(t *testing.T) {
	var log []string
	h := Chain(Trace(&log, "outer"), Reject("stop", "denied"), Trace(&log, "inner"))(Echo)

	if got := h("stop"); got != "denied" {
		t.Errorf("got %q, want \"denied\"", got)
	}
	want := []string{"outer", "outer:done"}
	if !slices.Equal(log, want) {
		t.Errorf("log = %v, want %v: the inner middleware must not run", log, want)
	}
}

func TestShortCircuitPassesOtherRequests(t *testing.T) {
	h := Chain(Reject("stop", "denied"), Tag("a"))(Echo)
	if got := h("go"); got != "<a>go</a>" {
		t.Errorf("got %q, want \"<a>go</a>\"", got)
	}
}

func TestChainNests(t *testing.T) {
	inner := Chain(Tag("b"), Tag("c"))
	if got := Chain(Tag("a"), inner)(Echo)("x"); got != "<a><b><c>x</c></b></a>" {
		t.Errorf("got %q, want \"<a><b><c>x</c></b></a>\"", got)
	}
}

func TestChainIsReusable(t *testing.T) {
	mw := Chain(Tag("a"), Upper())
	if got, want := mw(Echo)("x"), "<a>X</a>"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got, want := mw(Shout)("y"), "<a>Y!</a>"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
