package observerpanicbug

import (
	"slices"
	"strings"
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
	if len(s.Failures) != 0 {
		t.Errorf("failures = %v, want none", s.Failures)
	}
}

func TestPanicDoesNotEscape(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Notify panicked: %v", r)
		}
	}()

	var s Subject
	s.Attach(ObserverFunc(func(string) { panic("plugin exploded") }))
	s.Notify("x")
}

func TestPanicDoesNotStopDelivery(t *testing.T) {
	var s Subject
	var got []string

	s.Attach(ObserverFunc(func(string) { got = append(got, "a") }))
	s.Attach(ObserverFunc(func(string) { panic("boom") }))
	s.Attach(ObserverFunc(func(string) { got = append(got, "c") }))

	s.Notify("x")

	if !slices.Equal(got, []string{"a", "c"}) {
		t.Errorf("got %v, want [a c]: delivery must continue past a panicking observer", got)
	}
}

func TestFailureIsRecorded(t *testing.T) {
	var s Subject
	s.Attach(ObserverFunc(func(string) {}))
	s.Attach(ObserverFunc(func(string) { panic("boom") }))

	s.Notify("x")

	if len(s.Failures) != 1 {
		t.Fatalf("failures = %v, want one entry", s.Failures)
	}
	if !strings.Contains(s.Failures[0], "observer 1") || !strings.Contains(s.Failures[0], "boom") {
		t.Errorf("failure = %q, want it to name observer 1 and the panic value", s.Failures[0])
	}
}

func TestSeveralPanics(t *testing.T) {
	var s Subject
	var got []string

	s.Attach(ObserverFunc(func(string) { panic("first") }))
	s.Attach(ObserverFunc(func(string) { got = append(got, "b") }))
	s.Attach(ObserverFunc(func(string) { panic("third") }))

	s.Notify("x")

	if !slices.Equal(got, []string{"b"}) {
		t.Errorf("got %v, want [b]", got)
	}
	if len(s.Failures) != 2 {
		t.Errorf("failures = %v, want two entries", s.Failures)
	}
}

func TestPanickingObserverStaysAttached(t *testing.T) {
	var s Subject
	calls := 0
	s.Attach(ObserverFunc(func(string) {
		calls++
		panic("boom")
	}))

	s.Notify("x")
	s.Notify("y")

	if calls != 2 {
		t.Errorf("calls = %d, want 2: the observer is not detached", calls)
	}
	if s.Count() != 1 {
		t.Errorf("Count = %d, want 1", s.Count())
	}
	if len(s.Failures) != 2 {
		t.Errorf("failures = %v, want two entries", s.Failures)
	}
}

func TestNilPanicValue(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Notify panicked: %v", r)
		}
	}()

	var s Subject
	s.Attach(ObserverFunc(func(string) { panic(error(nil)) }))
	s.Attach(ObserverFunc(func(string) {}))

	s.Notify("x")

	if len(s.Failures) != 1 {
		t.Errorf("failures = %v, want one entry", s.Failures)
	}
}
