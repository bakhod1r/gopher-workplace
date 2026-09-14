package observernotify

import (
	"slices"
	"testing"
)

func TestZeroSubjectIsUsable(t *testing.T) {
	var s Subject
	s.Notify("nobody listening") // must not panic
	if s.Count() != 0 {
		t.Errorf("Count = %d, want 0", s.Count())
	}
}

func TestNotifyReachesObservers(t *testing.T) {
	var s Subject
	r := &Recorder{}
	s.Attach(r)

	s.Notify("started")
	s.Notify("stopped")

	if !slices.Equal(r.Events, []string{"started", "stopped"}) {
		t.Errorf("events = %v, want [started stopped]", r.Events)
	}
}

func TestNotifyOrder(t *testing.T) {
	var s Subject
	var order []string
	s.Attach(ObserverFunc(func(string) { order = append(order, "first") }))
	s.Attach(ObserverFunc(func(string) { order = append(order, "second") }))
	s.Attach(ObserverFunc(func(string) { order = append(order, "third") }))

	s.Notify("x")

	if !slices.Equal(order, []string{"first", "second", "third"}) {
		t.Errorf("order = %v, want [first second third]", order)
	}
}

func TestObserverFunc(t *testing.T) {
	got := ""
	var o Observer = ObserverFunc(func(e string) { got = e })
	o.OnEvent("hello")
	if got != "hello" {
		t.Errorf("got %q, want \"hello\"", got)
	}
}

func TestNilObserverIsIgnored(t *testing.T) {
	var s Subject
	s.Attach(nil)
	if s.Count() != 0 {
		t.Errorf("Count = %d, want 0", s.Count())
	}
	s.Notify("x") // must not panic
}

func TestSameObserverTwice(t *testing.T) {
	var s Subject
	r := &Recorder{}
	s.Attach(r)
	s.Attach(r)

	s.Notify("x")

	if !slices.Equal(r.Events, []string{"x", "x"}) {
		t.Errorf("events = %v, want [x x]", r.Events)
	}
	if s.Count() != 2 {
		t.Errorf("Count = %d, want 2", s.Count())
	}
}

func TestObserversAreIndependent(t *testing.T) {
	var s Subject
	a, b := &Recorder{}, &Recorder{}
	s.Attach(a)
	s.Attach(b)

	s.Notify("x")

	if len(a.Events) != 1 || len(b.Events) != 1 {
		t.Errorf("a=%v b=%v, want one event each", a.Events, b.Events)
	}
}

func TestSubjectsAreIndependent(t *testing.T) {
	var s1, s2 Subject
	r := &Recorder{}
	s1.Attach(r)

	s2.Notify("from s2")

	if len(r.Events) != 0 {
		t.Errorf("events = %v, want none: the observer is attached to another subject", r.Events)
	}
}

func TestAttachDuringNoDelivery(t *testing.T) {
	var s Subject
	late := &Recorder{}
	s.Attach(ObserverFunc(func(string) {}))
	s.Notify("before")
	s.Attach(late)
	s.Notify("after")

	if !slices.Equal(late.Events, []string{"after"}) {
		t.Errorf("events = %v, want [after]: an observer only sees events after it attaches", late.Events)
	}
}
