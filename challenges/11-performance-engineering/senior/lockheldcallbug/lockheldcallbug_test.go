package lockheldcallbug

import (
	"sync/atomic"
	"testing"
	"time"
)

func waitFor(t *testing.T, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Add did not return: the observer is waiting for a lock Add still holds")
	}
}

func TestObserverCanReadTheRegistry(t *testing.T) {
	r := NewRegistry()
	var seen atomic.Int64
	r.Observe(func(name string) { seen.Store(r.Get(name)) })
	waitFor(t, func() { r.Add("a", 1) })
	if got := seen.Load(); got != 1 {
		t.Errorf("observer saw %d, want 1", got)
	}
}

func TestObserverRunsForEachAdd(t *testing.T) {
	r := NewRegistry()
	var n atomic.Int64
	r.Observe(func(string) { n.Add(1) })
	waitFor(t, func() {
		r.Add("a", 1)
		r.Add("b", 2)
	})
	if got := n.Load(); got != 2 {
		t.Errorf("observer ran %d times, want 2", got)
	}
}

func TestSeveralObservers(t *testing.T) {
	r := NewRegistry()
	var n atomic.Int64
	r.Observe(func(string) { n.Add(1) })
	r.Observe(func(name string) { n.Add(r.Get(name)) })
	waitFor(t, func() { r.Add("a", 4) })
	if got := n.Load(); got != 5 {
		t.Errorf("n = %d, want 5", got)
	}
}

func TestAddWithoutObservers(t *testing.T) {
	r := NewRegistry()
	waitFor(t, func() { r.Add("a", 3) })
	if got := r.Get("a"); got != 3 {
		t.Errorf("Get = %d, want 3", got)
	}
}
