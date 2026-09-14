package observerunsub

import (
	"slices"
	"testing"
)

type recorder struct{ events []string }

func (r *recorder) OnEvent(e string) { r.events = append(r.events, e) }

func TestSubscribeAndNotify(t *testing.T) {
	s := NewSubject()
	r := &recorder{}
	s.Subscribe(r)

	s.Notify("a")

	if !slices.Equal(r.events, []string{"a"}) {
		t.Errorf("events = %v, want [a]", r.events)
	}
}

func TestCancelDetaches(t *testing.T) {
	s := NewSubject()
	r := &recorder{}
	sub := s.Subscribe(r)

	s.Notify("a")
	sub.Cancel()
	s.Notify("b")

	if !slices.Equal(r.events, []string{"a"}) {
		t.Errorf("events = %v, want [a]", r.events)
	}
	if s.Count() != 0 {
		t.Errorf("Count = %d, want 0 after cancel", s.Count())
	}
}

func TestCancelTwiceIsSafe(t *testing.T) {
	s := NewSubject()
	r := &recorder{}
	sub := s.Subscribe(r)

	sub.Cancel()
	sub.Cancel()

	if s.Count() != 0 {
		t.Errorf("Count = %d, want 0", s.Count())
	}
	s.Notify("x")
	if len(r.events) != 0 {
		t.Errorf("events = %v, want none", r.events)
	}
}

func TestCancelOneOfMany(t *testing.T) {
	s := NewSubject()
	a, b, c := &recorder{}, &recorder{}, &recorder{}
	s.Subscribe(a)
	subB := s.Subscribe(b)
	s.Subscribe(c)

	subB.Cancel()
	s.Notify("x")

	if len(a.events) != 1 || len(c.events) != 1 {
		t.Errorf("a=%v c=%v, want one event each", a.events, c.events)
	}
	if len(b.events) != 0 {
		t.Errorf("b=%v, want none", b.events)
	}
	if s.Count() != 2 {
		t.Errorf("Count = %d, want 2", s.Count())
	}
}

func TestOrderSurvivesCancellation(t *testing.T) {
	s := NewSubject()
	var order []string
	s.Subscribe(ObserverFunc(func(string) { order = append(order, "first") }))
	sub := s.Subscribe(ObserverFunc(func(string) { order = append(order, "second") }))
	s.Subscribe(ObserverFunc(func(string) { order = append(order, "third") }))

	sub.Cancel()
	s.Notify("x")

	if !slices.Equal(order, []string{"first", "third"}) {
		t.Errorf("order = %v, want [first third]", order)
	}
}

func TestSameObserverTwiceHasTwoSubscriptions(t *testing.T) {
	s := NewSubject()
	r := &recorder{}
	first := s.Subscribe(r)
	s.Subscribe(r)

	first.Cancel()
	s.Notify("x")

	if !slices.Equal(r.events, []string{"x"}) {
		t.Errorf("events = %v, want [x]: only one of the two subscriptions was cancelled", r.events)
	}
}

func TestNilObserver(t *testing.T) {
	s := NewSubject()
	sub := s.Subscribe(nil)
	if s.Count() != 0 {
		t.Errorf("Count = %d, want 0", s.Count())
	}
	sub.Cancel() // must not panic
	s.Notify("x")
}

func TestCancelledSubscriptionsDoNotLeak(t *testing.T) {
	s := NewSubject()
	for range 100 {
		sub := s.Subscribe(&recorder{})
		sub.Cancel()
	}
	if s.Count() != 0 {
		t.Errorf("Count = %d, want 0: cancelled subscribers must be released", s.Count())
	}
}

func TestSubscribeAfterNotify(t *testing.T) {
	s := NewSubject()
	s.Notify("before")

	r := &recorder{}
	s.Subscribe(r)
	s.Notify("after")

	if !slices.Equal(r.events, []string{"after"}) {
		t.Errorf("events = %v, want [after]", r.events)
	}
}
