package decoratedoublewrapbug

import "testing"

func TestNoMiddleware(t *testing.T) {
	if got := NewRouter(Echo).Handler()("x"); got != "x" {
		t.Errorf("got %q, want \"x\"", got)
	}
}

func TestMiddlewareAppliedOnce(t *testing.T) {
	r := NewRouter(Echo).Use(Tag("a"))
	if got := r.Handler()("x"); got != "<a>x</a>" {
		t.Errorf("got %q, want \"<a>x</a>\"", got)
	}
}

func TestTwoMiddlewaresInOrder(t *testing.T) {
	r := NewRouter(Echo).Use(Tag("a")).Use(Tag("b"))
	if got := r.Handler()("x"); got != "<a><b>x</b></a>" {
		t.Errorf("got %q, want \"<a><b>x</b></a>\"", got)
	}
}

func TestHandlerIsStableAcrossCalls(t *testing.T) {
	r := NewRouter(Echo).Use(Tag("a"))
	first := r.Handler()("x")
	second := r.Handler()("x")
	if first != second {
		t.Errorf("Handler() twice = %q then %q, want the same result", first, second)
	}
	if second != "<a>x</a>" {
		t.Errorf("second call = %q, want \"<a>x</a>\"", second)
	}
}

func TestSideEffectsRunOncePerRequest(t *testing.T) {
	c := &Counter{}
	r := NewRouter(Echo).Use(Count(c))

	h := r.Handler()
	_ = h("x")
	if c.N != 1 {
		t.Errorf("counter = %d, want 1 after one request", c.N)
	}

	_ = r.Handler()("x")
	if c.N != 2 {
		t.Errorf("counter = %d, want 2 after two requests", c.N)
	}
}

func TestManyHandlerCallsDoNotStack(t *testing.T) {
	r := NewRouter(Echo).Use(Tag("a"))
	for range 3 {
		_ = r.Handler()
	}
	if got := r.Handler()("x"); got != "<a>x</a>" {
		t.Errorf("got %q, want \"<a>x</a>\": layers must not accumulate", got)
	}
}

func TestUseAfterHandlerRebuilds(t *testing.T) {
	r := NewRouter(Echo).Use(Tag("a"))
	_ = r.Handler()("x")

	r.Use(Tag("b"))
	if got := r.Handler()("x"); got != "<a><b>x</b></a>" {
		t.Errorf("got %q, want \"<a><b>x</b></a>\"", got)
	}
}

func TestRoutersAreIndependent(t *testing.T) {
	a := NewRouter(Echo).Use(Tag("a"))
	b := NewRouter(Echo).Use(Tag("b"))
	if got := a.Handler()("x"); got != "<a>x</a>" {
		t.Errorf("got %q, want \"<a>x</a>\"", got)
	}
	if got := b.Handler()("x"); got != "<b>x</b>" {
		t.Errorf("got %q, want \"<b>x</b>\"", got)
	}
}
