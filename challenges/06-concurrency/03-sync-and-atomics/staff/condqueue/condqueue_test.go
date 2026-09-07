package condqueue

import (
	"runtime"
	"sync"
	"sync/atomic"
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
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestTakeConsumesReleasedTickets(t *testing.T) {
	b := NewBooth()
	b.Release(3)

	for i := 0; i < 3; i++ {
		b.Take()
	}

	if got := b.Taken(); got != 3 {
		t.Fatalf("Taken() = %d, want 3", got)
	}
	if b.Overdrawn() {
		t.Fatal("the booth handed out a ticket it did not have")
	}
}

// TestBurstReleaseWakesEverybody is the discriminator: many workers wait, and a
// single ticket is released. Exactly one of them may proceed — the rest must go
// back to waiting.
func TestBurstReleaseWakesEverybody(t *testing.T) {
	const workers = 64

	base := runtime.NumGoroutine()

	b := NewBooth()

	var waiting atomic.Int64
	var done atomic.Int64
	for i := 0; i < workers; i++ {
		go func() {
			waiting.Add(1)
			b.Take()
			done.Add(1)
		}()
	}
	settle(t, "every worker to be waiting",
		func() bool { return waiting.Load() == workers })

	b.Release(1)

	settle(t, "one worker to claim the ticket",
		func() bool { return done.Load() >= 1 })

	// Give the woken workers time to misbehave before checking.
	time.Sleep(50 * time.Millisecond)

	if got := done.Load(); got != 1 {
		t.Fatalf("%d workers returned from Take() on a single released ticket — a woken "+
			"worker must re-check the condition before claiming", got)
	}
	if b.Overdrawn() {
		t.Fatal("the booth went overdrawn — tickets were handed out that did not exist")
	}

	// Let the rest finish so nothing is left parked.
	b.Release(workers - 1)
	settle(t, "the remaining workers to be served",
		func() bool { return done.Load() == workers })

	settle(t, "the workers to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestTicketsAreConservedUnderLoad applies the pressure: tickets released in
// uneven bursts, more workers than tickets, and every ticket accounted for.
func TestTicketsAreConservedUnderLoad(t *testing.T) {
	const workers, bursts = 200, 40

	b := NewBooth()

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b.Take()
		}()
	}

	released := 0
	for i := 0; i < bursts; i++ {
		n := 1 + i%9
		if released+n > workers {
			n = workers - released
		}
		if n == 0 {
			break
		}
		b.Release(n)
		released += n
	}
	if released < workers {
		b.Release(workers - released)
	}

	waited := make(chan struct{})
	go func() {
		wg.Wait()
		close(waited)
	}()
	select {
	case <-waited:
	case <-time.After(waitLimit):
		t.Fatal("workers are still waiting although every ticket was released")
	}

	if got := b.Taken(); got != workers {
		t.Fatalf("Taken() = %d, want %d", got, workers)
	}
	if b.Overdrawn() {
		t.Fatal("the booth went overdrawn")
	}
}
