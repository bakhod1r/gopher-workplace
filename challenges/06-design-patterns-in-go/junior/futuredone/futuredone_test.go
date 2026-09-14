package futuredone

import (
	"sync"
	"testing"
	"time"
)

// mustNotBlock runs fn and fails the test if it has not returned within a second.
func mustNotBlock(t *testing.T, what string, fn func()) {
	t.Helper()

	done := make(chan struct{})
	go func() {
		defer close(done)
		fn()
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatalf("%s did not return within a second: it must never block", what)
	}
}

func TestUnresolvedIsNotDone(t *testing.T) {
	f := New[int]()

	var done bool
	mustNotBlock(t, "IsDone on an unresolved future", func() { done = f.IsDone() })

	if done {
		t.Error("IsDone = true on an unresolved future, want false")
	}
}

func TestResolvedIsDone(t *testing.T) {
	f := New[int]()
	f.Resolve(5)

	var done bool
	mustNotBlock(t, "IsDone", func() { done = f.IsDone() })

	if !done {
		t.Error("IsDone = false after Resolve, want true")
	}
}

func TestTryGetOnUnresolved(t *testing.T) {
	f := New[string]()

	var (
		v  string
		ok bool
	)
	mustNotBlock(t, "TryGet on an unresolved future", func() { v, ok = f.TryGet() })

	if ok {
		t.Error("TryGet ok = true on an unresolved future, want false")
	}
	if v != "" {
		t.Errorf("TryGet value = %q, want the zero value", v)
	}
}

func TestTryGetOnResolved(t *testing.T) {
	f := New[string]()
	f.Resolve("ok")

	var (
		v  string
		ok bool
	)
	mustNotBlock(t, "TryGet", func() { v, ok = f.TryGet() })

	if !ok || v != "ok" {
		t.Errorf("TryGet = (%q, %v), want (\"ok\", true)", v, ok)
	}
}

func TestGetStillBlocksUntilResolved(t *testing.T) {
	f := New[int]()

	go func() {
		time.Sleep(50 * time.Millisecond)
		f.Resolve(11)
	}()

	var got int
	start := time.Now()
	mustNotBlock(t, "Get", func() { got = f.Get() })

	if got != 11 {
		t.Errorf("Get = %d, want 11", got)
	}
	if elapsed := time.Since(start); elapsed < 20*time.Millisecond {
		t.Errorf("Get returned after %v, want it to wait for the producer", elapsed)
	}
}

func TestPollingLoop(t *testing.T) {
	f := New[int]()

	go func() {
		time.Sleep(30 * time.Millisecond)
		f.Resolve(1)
	}()

	polls := 0
	deadline := time.Now().Add(2 * time.Second)
	for !f.IsDone() {
		polls++
		if time.Now().After(deadline) {
			t.Fatal("IsDone never became true after Resolve")
		}
		time.Sleep(time.Millisecond)
	}

	if polls == 0 {
		t.Error("IsDone was already true before the producer resolved")
	}
	if v, ok := f.TryGet(); !ok || v != 1 {
		t.Errorf("TryGet after IsDone = (%d, %v), want (1, true)", v, ok)
	}
}

func TestFirstResolveWins(t *testing.T) {
	f := New[int]()
	f.Resolve(1)
	f.Resolve(2)

	if v, ok := f.TryGet(); !ok || v != 1 {
		t.Errorf("TryGet = (%d, %v), want (1, true)", v, ok)
	}
}

func TestConcurrentPeeksAndResolves(t *testing.T) {
	f := New[int]()

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 200 {
				if v, ok := f.TryGet(); ok && v != 7 {
					t.Errorf("TryGet returned %d, want 7 once settled", v)
					return
				}
			}
		}()
	}
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			f.Resolve(7)
		}()
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("concurrent TryGet and Resolve did not finish")
	}

	if !f.IsDone() {
		t.Error("IsDone = false after the future was resolved")
	}
}
