package observerslowbug

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestEveryObserverIsNotified(t *testing.T) {
	var s Subject
	var mu sync.Mutex
	seen := map[string]int{}

	for _, name := range []string{"a", "b", "c"} {
		s.Attach(ObserverFunc(func(e string) {
			mu.Lock()
			seen[name+":"+e]++
			mu.Unlock()
		}))
	}

	s.Notify("x")

	mu.Lock()
	defer mu.Unlock()
	if len(seen) != 3 {
		t.Fatalf("seen = %v, want three entries", seen)
	}
	for k, n := range seen {
		if n != 1 {
			t.Errorf("%s delivered %d times, want 1", k, n)
		}
	}
}

func TestNotifyWaitsForEveryObserver(t *testing.T) {
	var s Subject
	var done atomic.Int32

	for range 4 {
		s.Attach(ObserverFunc(func(string) {
			time.Sleep(20 * time.Millisecond)
			done.Add(1)
		}))
	}

	s.Notify("x")

	if got := done.Load(); got != 4 {
		t.Errorf("%d observers finished, want 4: Notify must wait for all of them", got)
	}
}

// TestSlowObserversRunConcurrently is the graded test: eight observers each
// sleeping 50ms must cost about 50ms in total, not 400ms.
func TestSlowObserversRunConcurrently(t *testing.T) {
	const observers = 8
	const delay = 50 * time.Millisecond

	var s Subject
	var done atomic.Int32
	for range observers {
		s.Attach(ObserverFunc(func(string) {
			time.Sleep(delay)
			done.Add(1)
		}))
	}

	start := time.Now()
	s.Notify("x")
	elapsed := time.Since(start)

	if got := done.Load(); got != observers {
		t.Fatalf("%d observers finished, want %d", got, observers)
	}
	if ceiling := delay * 4; elapsed > ceiling {
		t.Errorf("Notify took %v, want under %v: one slow observer must not block the others (serial would be %v)",
			elapsed, ceiling, delay*observers)
	}
}

func TestConcurrentNotify(t *testing.T) {
	var s Subject
	var count atomic.Int32
	for range 4 {
		s.Attach(ObserverFunc(func(string) { count.Add(1) }))
	}

	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.Notify("x")
		}()
	}
	wg.Wait()

	if got := count.Load(); got != 64 {
		t.Errorf("deliveries = %d, want 64", got)
	}
}

func TestAttachDuringNotify(t *testing.T) {
	var s Subject
	var count atomic.Int32

	s.Attach(ObserverFunc(func(string) {
		count.Add(1)
		s.Attach(ObserverFunc(func(string) { count.Add(1) }))
	}))

	s.Notify("x")
	if got := count.Load(); got != 1 {
		t.Errorf("deliveries = %d, want 1", got)
	}

	s.Notify("y")
	if got := count.Load(); got != 3 {
		t.Errorf("deliveries = %d, want 3", got)
	}
}

func TestNoObservers(t *testing.T) {
	var s Subject
	s.Notify("x")
}
