package futurevalue

import (
	"sync"
	"testing"
	"time"
)

// get calls f.Get() and fails the test if it has not returned within a second —
// a Get that never wakes would otherwise hang the test binary.
func get[T any](t *testing.T, f *Future[T]) T {
	t.Helper()

	var v T
	done := make(chan struct{})
	go func() {
		defer close(done)
		v = f.Get()
	}()

	select {
	case <-done:
		return v
	case <-time.After(time.Second):
		t.Fatal("Get did not return within a second: a resolved future must wake every waiter")
		return v
	}
}

func TestGetReturnsTheResolvedValue(t *testing.T) {
	f := New[int]()
	f.Resolve(7)

	if got := get(t, f); got != 7 {
		t.Errorf("Get = %d, want 7", got)
	}
}

func TestGetBlocksUntilResolved(t *testing.T) {
	f := New[string]()

	started := make(chan struct{})
	go func() {
		close(started)
		time.Sleep(50 * time.Millisecond)
		f.Resolve("late")
	}()
	<-started

	start := time.Now()
	got := get(t, f)
	if got != "late" {
		t.Errorf("Get = %q, want \"late\"", got)
	}
	if elapsed := time.Since(start); elapsed < 20*time.Millisecond {
		t.Errorf("Get returned after %v, want it to wait for the producer", elapsed)
	}
}

func TestGetIsRepeatable(t *testing.T) {
	f := New[int]()
	f.Resolve(42)

	for i := range 3 {
		if got := get(t, f); got != 42 {
			t.Errorf("Get call %d = %d, want 42", i, got)
		}
	}
}

func TestFirstResolveWins(t *testing.T) {
	f := New[int]()
	f.Resolve(1)
	f.Resolve(2)
	f.Resolve(3)

	if got := get(t, f); got != 1 {
		t.Errorf("Get = %d, want 1: the first Resolve settles the future", got)
	}
}

func TestEveryWaiterIsWoken(t *testing.T) {
	f := New[int]()

	const waiters = 8
	var wg sync.WaitGroup
	seen := make([]int, waiters)
	for i := range waiters {
		wg.Add(1)
		go func() {
			defer wg.Done()
			seen[i] = f.Get()
		}()
	}

	f.Resolve(99)

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("not every waiter was woken by Resolve")
	}

	for i, got := range seen {
		if got != 99 {
			t.Errorf("waiter %d saw %d, want 99", i, got)
		}
	}
}

func TestFuturesAreIndependent(t *testing.T) {
	a := New[int]()
	b := New[int]()
	a.Resolve(1)
	b.Resolve(2)

	if got := get(t, a); got != 1 {
		t.Errorf("a.Get = %d, want 1", got)
	}
	if got := get(t, b); got != 2 {
		t.Errorf("b.Get = %d, want 2", got)
	}
}

func TestConcurrentResolvesDoNotPanic(t *testing.T) {
	f := New[int]()

	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			f.Resolve(i)
		}()
	}
	wg.Wait()

	if got := get(t, f); got < 0 || got > 7 {
		t.Errorf("Get = %d, want one of the resolved values", got)
	}
}
