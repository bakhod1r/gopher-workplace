package observerlockbug

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// runNotify calls s.Notify(event) and fails the test if it has not returned within
// a second — a deadlocked Notify would otherwise hang the test binary.
func runNotify(t *testing.T, s *Subject, event string) {
	t.Helper()

	done := make(chan struct{})
	go func() {
		defer close(done)
		s.Notify(event)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Notify did not return within a second: an observer calling back into the subject deadlocked")
	}
}

func TestNotifyDelivers(t *testing.T) {
	var s Subject
	var got []string
	for _, name := range []string{"a", "b"} {
		s.Attach(ObserverFunc(func(string) { got = append(got, name) }))
	}

	runNotify(t, &s, "x")

	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Errorf("got %v, want [a b]", got)
	}
}

func TestObserverMayAttachDuringDelivery(t *testing.T) {
	var s Subject
	var count atomic.Int32

	s.Attach(ObserverFunc(func(string) {
		count.Add(1)
		s.Attach(ObserverFunc(func(string) { count.Add(1) }))
	}))

	runNotify(t, &s, "x")

	if got := count.Load(); got != 1 {
		t.Errorf("deliveries = %d, want 1: the late observer waits for the next event", got)
	}
	if s.Count() != 2 {
		t.Errorf("Count = %d, want 2", s.Count())
	}

	runNotify(t, &s, "y")
	if got := count.Load(); got != 3 {
		t.Errorf("deliveries = %d, want 3", got)
	}
}

func TestObserverMayReadCountDuringDelivery(t *testing.T) {
	var s Subject
	seen := -1

	s.Attach(ObserverFunc(func(string) { seen = s.Count() }))

	runNotify(t, &s, "x")

	if seen != 1 {
		t.Errorf("Count seen from inside an observer = %d, want 1", seen)
	}
}

func TestObserverMayPublishDerivedEvent(t *testing.T) {
	var s Subject
	var mu sync.Mutex
	var events []string

	s.Attach(ObserverFunc(func(e string) {
		mu.Lock()
		events = append(events, e)
		mu.Unlock()
		if e == "x" {
			s.Notify("derived")
		}
	}))

	runNotify(t, &s, "x")

	mu.Lock()
	defer mu.Unlock()
	if len(events) != 2 || events[0] != "x" || events[1] != "derived" {
		t.Errorf("events = %v, want [x derived]", events)
	}
}

func TestConcurrentNotifyAndAttach(t *testing.T) {
	var s Subject
	var count atomic.Int32
	for range 4 {
		s.Attach(ObserverFunc(func(string) { count.Add(1) }))
	}

	var wg sync.WaitGroup
	done := make(chan struct{})

	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 50 {
				s.Notify("x")
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for range 20 {
			s.Attach(ObserverFunc(func(string) { count.Add(1) }))
		}
	}()

	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("concurrent Notify and Attach did not finish")
	}

	if count.Load() == 0 {
		t.Error("no deliveries recorded")
	}
}

func TestNoObservers(t *testing.T) {
	var s Subject
	runNotify(t, &s, "x")
}
