package observeronce

import (
	"slices"
	"strings"
	"testing"
)

type recorder struct{ events []string }

func (r *recorder) OnEvent(e string) { r.events = append(r.events, e) }

func TestAttachIsPermanent(t *testing.T) {
	var s Subject
	r := &recorder{}
	s.Attach(r)

	s.Notify("a")
	s.Notify("b")

	if !slices.Equal(r.events, []string{"a", "b"}) {
		t.Errorf("events = %v, want [a b]", r.events)
	}
	if s.Count() != 1 {
		t.Errorf("Count = %d, want 1", s.Count())
	}
}

func TestOnceFiresOnce(t *testing.T) {
	var s Subject
	r := &recorder{}
	s.Once(r)

	s.Notify("a")
	s.Notify("b")

	if !slices.Equal(r.events, []string{"a"}) {
		t.Errorf("events = %v, want [a]", r.events)
	}
	if s.Count() != 0 {
		t.Errorf("Count = %d, want 0 after the one-shot fired", s.Count())
	}
}

func TestOnceIsDetachedBeforeDelivery(t *testing.T) {
	var s Subject
	r := &recorder{}
	s.Once(ObserverFunc(func(e string) {
		r.OnEvent(e)
		if e == "a" {
			s.Notify("re-entrant") // must not reach this one-shot again
		}
	}))

	s.Notify("a")

	if !slices.Equal(r.events, []string{"a"}) {
		t.Errorf("events = %v, want [a]: a one-shot must not be re-entered", r.events)
	}
}

func TestWhile(t *testing.T) {
	var s Subject
	r := &recorder{}
	s.While(r, func(e string) bool { return strings.HasPrefix(e, "job.") })

	s.Notify("job.started")
	s.Notify("job.done")
	s.Notify("user.login") // rejected: detaches
	s.Notify("job.again")  // gone

	if !slices.Equal(r.events, []string{"job.started", "job.done"}) {
		t.Errorf("events = %v, want [job.started job.done]", r.events)
	}
	if s.Count() != 0 {
		t.Errorf("Count = %d, want 0", s.Count())
	}
}

func TestWhileRejectingImmediately(t *testing.T) {
	var s Subject
	r := &recorder{}
	s.While(r, func(string) bool { return false })

	s.Notify("a")

	if len(r.events) != 0 {
		t.Errorf("events = %v, want none: the predicate is consulted before delivery", r.events)
	}
	if s.Count() != 0 {
		t.Errorf("Count = %d, want 0", s.Count())
	}
}

func TestMixedRegistrations(t *testing.T) {
	var s Subject
	perm, once, cond := &recorder{}, &recorder{}, &recorder{}

	s.Attach(perm)
	s.Once(once)
	s.While(cond, func(e string) bool { return e != "stop" })

	s.Notify("a")
	s.Notify("stop")
	s.Notify("b")

	if !slices.Equal(perm.events, []string{"a", "stop", "b"}) {
		t.Errorf("permanent = %v, want [a stop b]", perm.events)
	}
	if !slices.Equal(once.events, []string{"a"}) {
		t.Errorf("once = %v, want [a]", once.events)
	}
	if !slices.Equal(cond.events, []string{"a"}) {
		t.Errorf("conditional = %v, want [a]", cond.events)
	}
	if s.Count() != 1 {
		t.Errorf("Count = %d, want 1 (only the permanent observer)", s.Count())
	}
}

func TestOrderIsRegistrationOrder(t *testing.T) {
	var s Subject
	var order []string
	s.Attach(ObserverFunc(func(string) { order = append(order, "attach") }))
	s.Once(ObserverFunc(func(string) { order = append(order, "once") }))
	s.While(ObserverFunc(func(string) { order = append(order, "while") }), func(string) bool { return true })

	s.Notify("x")

	if !slices.Equal(order, []string{"attach", "once", "while"}) {
		t.Errorf("order = %v, want [attach once while]", order)
	}
}

func TestZeroSubject(t *testing.T) {
	var s Subject
	s.Notify("x")
	if s.Count() != 0 {
		t.Errorf("Count = %d, want 0", s.Count())
	}
}

func TestManyOnceObservers(t *testing.T) {
	var s Subject
	hits := 0
	for range 100 {
		s.Once(ObserverFunc(func(string) { hits++ }))
	}

	s.Notify("x")
	s.Notify("y")

	if hits != 100 {
		t.Errorf("hits = %d, want 100", hits)
	}
	if s.Count() != 0 {
		t.Errorf("Count = %d, want 0", s.Count())
	}
}
