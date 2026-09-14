package observermutatebug

import (
	"slices"
	"testing"
)

func TestNotifyReachesEveryone(t *testing.T) {
	var s Subject
	var got []string
	for _, name := range []string{"a", "b", "c"} {
		s.Attach(ObserverFunc(func(string) { got = append(got, name) }))
	}

	s.Notify("x")

	if !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Errorf("got %v, want [a b c]", got)
	}
}

func TestSelfDetachDoesNotSkipTheNext(t *testing.T) {
	var s Subject
	var got []string

	var idA int
	idA = s.Attach(ObserverFunc(func(string) {
		got = append(got, "a")
		s.Detach(idA)
	}))
	s.Attach(ObserverFunc(func(string) { got = append(got, "b") }))
	s.Attach(ObserverFunc(func(string) { got = append(got, "c") }))

	s.Notify("x")

	if !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Errorf("got %v, want [a b c]: detaching must not skip the following observer", got)
	}
	if s.Count() != 2 {
		t.Errorf("Count = %d, want 2", s.Count())
	}
}

func TestDetachingAPeerBeforeItRuns(t *testing.T) {
	var s Subject
	var got []string

	idB := 0
	s.Attach(ObserverFunc(func(string) {
		got = append(got, "a")
		s.Detach(idB)
	}))
	idB = s.Attach(ObserverFunc(func(string) { got = append(got, "b") }))
	s.Attach(ObserverFunc(func(string) { got = append(got, "c") }))

	s.Notify("x")

	if !slices.Equal(got, []string{"a", "c"}) {
		t.Errorf("got %v, want [a c]: b was detached before it was reached", got)
	}
}

func TestDetachingEveryoneMidNotify(t *testing.T) {
	var s Subject
	var got []string

	ids := make([]int, 0, 3)
	first := s.Attach(ObserverFunc(func(string) {
		got = append(got, "a")
		for _, id := range ids {
			s.Detach(id)
		}
	}))
	_ = first
	for _, name := range []string{"b", "c"} {
		ids = append(ids, s.Attach(ObserverFunc(func(string) { got = append(got, name) })))
	}

	s.Notify("x")

	if !slices.Equal(got, []string{"a"}) {
		t.Errorf("got %v, want [a]", got)
	}
}

func TestAttachDuringNotifyDoesNotReceiveTheCurrentEvent(t *testing.T) {
	var s Subject
	var got []string

	s.Attach(ObserverFunc(func(string) {
		got = append(got, "a")
		s.Attach(ObserverFunc(func(string) { got = append(got, "late") }))
	}))
	s.Attach(ObserverFunc(func(string) { got = append(got, "b") }))

	s.Notify("x")

	if !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("got %v, want [a b]: an observer attached mid-notify waits for the next event", got)
	}

	got = nil
	s.Notify("y")
	if !slices.Equal(got, []string{"a", "b", "late"}) {
		t.Errorf("second notify = %v, want [a b late]", got)
	}
}

func TestDetachUnknownID(t *testing.T) {
	var s Subject
	s.Attach(ObserverFunc(func(string) {}))
	s.Detach(999)
	if s.Count() != 1 {
		t.Errorf("Count = %d, want 1", s.Count())
	}
}

func TestNotifyAfterAllDetached(t *testing.T) {
	var s Subject
	id := s.Attach(ObserverFunc(func(string) { t.Error("detached observer was notified") }))
	s.Detach(id)
	s.Notify("x")
}
