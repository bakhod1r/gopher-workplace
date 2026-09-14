package dedupettl

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

// clock is a hand-driven clock so the tests do not depend on wall time.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func newClock() *clock {
	return &clock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func TestDuplicatesInsideTheWindowAreDropped(t *testing.T) {
	c := newClock()
	w := NewWindow(time.Minute, c.Now)

	if !w.FirstTime("m1") {
		t.Fatal("the first delivery was treated as a duplicate")
	}
	for i := 0; i < 5; i++ {
		c.advance(time.Second)
		if w.FirstTime("m1") {
			t.Fatalf("redelivery %d inside the window was treated as new", i)
		}
	}
	if !w.FirstTime("m2") {
		t.Fatal("a different id was treated as a duplicate")
	}
}

// TestIdsExpireAfterTheWindow is the discriminator: the broker redelivers long
// after the window, which is a new message as far as this process is concerned.
func TestIdsExpireAfterTheWindow(t *testing.T) {
	c := newClock()
	w := NewWindow(time.Minute, c.Now)

	w.FirstTime("m1")
	c.advance(2 * time.Minute)

	if !w.FirstTime("m1") {
		t.Fatal("an id was still suppressed after its window had passed — the window " +
			"never expires anything")
	}
}

// TestMemoryIsBounded is the resource ceiling: a day of traffic must not be
// remembered all at once.
func TestMemoryIsBounded(t *testing.T) {
	const ids = 5_000

	c := newClock()
	w := NewWindow(time.Minute, c.Now)

	for i := 0; i < ids; i++ {
		w.FirstTime(fmt.Sprintf("m%d", i))
		c.advance(40 * time.Millisecond) // 200 seconds of traffic
	}

	// Only the last minute of ids may still be held.
	if got := w.Size(); got > 2_000 {
		t.Fatalf("the window is holding %d ids after %v of traffic with a %v window — "+
			"this is the out-of-memory kill", got, 200*time.Second, time.Minute)
	}
	if got := w.Size(); got == 0 {
		t.Fatal("the window is holding nothing — it suppresses no duplicates at all")
	}
}

// TestExpiryDoesNotDropLiveIds keeps the suppression correct while expiring.
func TestExpiryDoesNotDropLiveIds(t *testing.T) {
	c := newClock()
	w := NewWindow(time.Minute, c.Now)

	w.FirstTime("old")
	c.advance(50 * time.Second)
	w.FirstTime("fresh")
	c.advance(20 * time.Second) // old is 70s, fresh is 20s

	if !w.FirstTime("old") {
		t.Fatal("an expired id was still suppressed")
	}
	if w.FirstTime("fresh") {
		t.Fatal("an id inside the window was treated as new")
	}
}

// TestConcurrentDeliveriesSuppressAllButOne keeps the accounting exact under a
// redelivery storm.
func TestConcurrentDeliveriesSuppressAllButOne(t *testing.T) {
	const deliveries = 500

	c := newClock()
	w := NewWindow(time.Minute, c.Now)

	var mu sync.Mutex
	firsts := 0
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < deliveries; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if w.FirstTime("m1") {
				mu.Lock()
				firsts++
				mu.Unlock()
			}
		}()
	}
	close(start)
	wg.Wait()

	if firsts != 1 {
		t.Fatalf("%d of %d concurrent deliveries were treated as new, want 1",
			firsts, deliveries)
	}
}
