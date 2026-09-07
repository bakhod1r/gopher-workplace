package unlockpath

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"testing"
	"time"
)

// waitLimit bounds every wait in this file: running out is reported as a
// failure, never left to hang.
const waitLimit = 3 * time.Second

func settle(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(waitLimit)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("timed out waiting for %s", what)
}

// within runs f under a hard bound so a cache left locked fails the test
// instead of hanging it.
func within(t *testing.T, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		f()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(waitLimit):
		t.Fatalf("%s never returned — the cache was left locked by an earlier call", what)
	}
}

func TestPutStoresAndRejects(t *testing.T) {
	c := NewCache(10)

	within(t, "Put(a, 4)", func() {
		if err := c.Put("a", 4); err != nil {
			t.Errorf("Put(a, 4) = %v, want nil", err)
		}
	})
	within(t, "Bytes()", func() {
		if got := c.Bytes(); got != 4 {
			t.Errorf("Bytes() = %d, want 4", got)
		}
	})

	within(t, "Put(b, 40)", func() {
		if err := c.Put("b", 40); !errors.Is(err, ErrTooLarge) {
			t.Errorf("Put(b, 40) = %v, want ErrTooLarge", err)
		}
	})
	within(t, "Len() after a rejection", func() {
		if got := c.Len(); got != 1 {
			t.Errorf("Len() = %d, want 1", got)
		}
	})
}

// TestCacheSurvivesRejections is the discriminator: a rejection is an ordinary
// outcome, and the very next operation must still work.
func TestCacheSurvivesRejections(t *testing.T) {
	c := NewCache(10)

	within(t, "the rejected Put", func() {
		if err := c.Put("big", 99); !errors.Is(err, ErrTooLarge) {
			t.Errorf("Put(big, 99) = %v, want ErrTooLarge", err)
		}
	})

	within(t, "the Put after a rejection", func() {
		if err := c.Put("small", 3); err != nil {
			t.Errorf("Put(small, 3) = %v, want nil", err)
		}
	})

	within(t, "Bytes() after a rejection", func() {
		if got := c.Bytes(); got != 3 {
			t.Errorf("Bytes() = %d, want 3", got)
		}
	})
}

// TestMixedTrafficStaysLive applies the pressure: many writers, half of whose
// entries are rejected, must all complete and leave the accounting exact.
func TestMixedTrafficStaysLive(t *testing.T) {
	const writers, each = 32, 500

	base := runtime.NumGoroutine()

	c := NewCache(10)

	done := make(chan struct{})
	go func() {
		defer close(done)
		var wg sync.WaitGroup
		for w := 0; w < writers; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := 0; i < each; i++ {
					size := 5
					if i%2 == 0 {
						size = 50 // rejected
					}
					_ = c.Put(fmt.Sprintf("k%d", w), size)
				}
			}()
		}
		wg.Wait()
	}()

	select {
	case <-done:
	case <-time.After(waitLimit):
		t.Fatal("the writers deadlocked — a rejected Put never released the lock")
	}

	if got := c.Len(); got != writers {
		t.Fatalf("Len() = %d, want %d", got, writers)
	}
	if got := c.Bytes(); got != writers*5 {
		t.Fatalf("Bytes() = %d, want %d", got, writers*5)
	}

	settle(t, "the writers to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
