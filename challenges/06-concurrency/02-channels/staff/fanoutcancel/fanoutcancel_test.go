package fanoutcancel

import (
	"runtime"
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

// publishWithin runs one Publish under a hard bound.
func publishWithin(t *testing.T, b *Bus, v int) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		b.Publish(v)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(waitLimit):
		t.Fatalf("Publish(%d) blocked — one wedged subscriber stopped the whole bus", v)
	}
}

func TestPublishReachesEverySubscriber(t *testing.T) {
	const subs, depth = 4, 2

	b := NewBus(subs, depth)
	publishWithin(t, b, 7)
	publishWithin(t, b, 9)

	for i := 0; i < subs; i++ {
		for _, want := range []int{7, 9} {
			select {
			case got := <-b.Sub(i):
				if got != want {
					t.Fatalf("subscriber %d received %d, want %d", i, got, want)
				}
			default:
				t.Fatalf("subscriber %d missed %d", i, want)
			}
		}
	}
	if got := b.Dropped(); got != 0 {
		t.Fatalf("Dropped() = %d, want 0 — nobody was lagging", got)
	}
}

// TestWedgedSubscribersDoNotStopTheBus is the discriminator and the pressure
// test: nobody drains while the bus publishes far more updates than the buffers
// hold. Publish must never block, every subscriber must keep the updates it had
// room for, in order, and the rest must be counted as dropped.
func TestWedgedSubscribersDoNotStopTheBus(t *testing.T) {
	const subs, depth, updates = 4, 1_000, 5_000

	base := runtime.NumGoroutine()

	b := NewBus(subs, depth)
	for i := 0; i < updates; i++ {
		publishWithin(t, b, i)
	}

	if got, want := b.Dropped(), int64(subs*(updates-depth)); got != want {
		t.Fatalf("Dropped() = %d, want %d — every update past a subscriber's buffer "+
			"must be dropped and counted", got, want)
	}

	b.Close()
	for i := 0; i < subs; i++ {
		next := 0
		for got := range b.Sub(i) {
			if got != next {
				t.Fatalf("subscriber %d received %d, want %d — the bus dropped from the "+
					"wrong end", i, got, next)
			}
			next++
		}
		if next != depth {
			t.Fatalf("subscriber %d held %d updates, want %d", i, next, depth)
		}
	}

	settle(t, "the publisher to leave nothing running",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
