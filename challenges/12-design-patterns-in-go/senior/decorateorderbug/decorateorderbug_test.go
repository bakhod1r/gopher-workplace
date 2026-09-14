package decorateorderbug

import (
	"slices"
	"testing"
)

func TestSingleMiddleware(t *testing.T) {
	if got := Chain(Tag("a"))(Echo)("x"); got != "<a>x</a>" {
		t.Errorf("got %q, want \"<a>x</a>\"", got)
	}
}

func TestFirstMiddlewareIsOutermost(t *testing.T) {
	if got := Chain(Tag("a"), Tag("b"))(Echo)("x"); got != "<a><b>x</b></a>" {
		t.Errorf("got %q, want \"<a><b>x</b></a>\"", got)
	}
}

func TestThreeDeep(t *testing.T) {
	if got := Chain(Tag("a"), Tag("b"), Tag("c"))(Echo)("x"); got != "<a><b><c>x</c></b></a>" {
		t.Errorf("got %q, want \"<a><b><c>x</c></b></a>\"", got)
	}
}

func TestCallOrder(t *testing.T) {
	var log []string
	_ = Chain(Trace(&log, "one"), Trace(&log, "two"))(Echo)("x")

	want := []string{"one", "two", "two:done", "one:done"}
	if !slices.Equal(log, want) {
		t.Errorf("log = %v, want %v", log, want)
	}
}

func TestShortCircuitStopsInnerMiddleware(t *testing.T) {
	var log []string
	h := Chain(Trace(&log, "outer"), Reject("stop", "denied"), Trace(&log, "inner"))(Echo)

	if got := h("stop"); got != "denied" {
		t.Errorf("got %q, want \"denied\"", got)
	}
	want := []string{"outer", "outer:done"}
	if !slices.Equal(log, want) {
		t.Errorf("log = %v, want %v: only the middleware outside the rejection runs", log, want)
	}
}

func TestSkipsNil(t *testing.T) {
	if got := Chain(nil, Tag("a"), nil, Tag("b"))(Echo)("x"); got != "<a><b>x</b></a>" {
		t.Errorf("got %q, want \"<a><b>x</b></a>\"", got)
	}
}

func TestEmptyChain(t *testing.T) {
	if got := Chain()(Echo)("x"); got != "x" {
		t.Errorf("got %q, want \"x\"", got)
	}
}

func TestChainIsReusable(t *testing.T) {
	mw := Chain(Tag("a"), Tag("b"))
	if got := mw(Echo)("x"); got != "<a><b>x</b></a>" {
		t.Errorf("got %q, want \"<a><b>x</b></a>\"", got)
	}
	if got := mw(Echo)("y"); got != "<a><b>y</b></a>" {
		t.Errorf("got %q, want \"<a><b>y</b></a>\"", got)
	}
}
