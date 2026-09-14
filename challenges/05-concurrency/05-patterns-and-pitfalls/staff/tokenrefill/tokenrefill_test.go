package tokenrefill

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
	}
	t.Fatalf("timed out waiting for %s", what)
}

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

func TestBurstIsCapacity(t *testing.T) {
	c := newClock()
	b := NewBucket(10, 100, c.Now)

	for i := 0; i < 10; i++ {
		if !b.Allow() {
			t.Fatalf("request %d was refused inside the burst", i)
		}
	}
	if b.Allow() {
		t.Fatal("the 11th request was allowed with no time elapsed — the burst is the " +
			"capacity, not a suggestion")
	}
}

// TestRefillIsProportionalToTime is the discriminator: a little time passes, and
// only a little capacity comes back.
func TestRefillIsProportionalToTime(t *testing.T) {
	c := newClock()
	b := NewBucket(10, 100, c.Now) // 100 tokens/second = 1 per 10ms

	for i := 0; i < 10; i++ {
		b.Allow()
	}

	c.advance(50 * time.Millisecond) // 5 tokens

	allowed := 0
	for i := 0; i < 20; i++ {
		if b.Allow() {
			allowed++
		}
	}

	if allowed != 5 {
		t.Fatalf("%d requests allowed after 50ms at 100/s, want 5 — the tenant is "+
			"getting capacity it did not buy", allowed)
	}
}

// TestRefillCapsAtCapacity keeps the burst bounded after a long idle period.
func TestRefillCapsAtCapacity(t *testing.T) {
	c := newClock()
	b := NewBucket(10, 100, c.Now)

	for i := 0; i < 10; i++ {
		b.Allow()
	}
	c.advance(time.Hour)

	allowed := 0
	for i := 0; i < 50; i++ {
		if b.Allow() {
			allowed++
		}
	}
	if allowed != 10 {
		t.Fatalf("%d requests allowed after an hour idle, want the %v-token burst",
			allowed, 10)
	}
}

// TestSustainedRateOverAWindow is the shape an operator would measure.
func TestSustainedRateOverAWindow(t *testing.T) {
	c := newClock()
	b := NewBucket(10, 100, c.Now)

	allowed := 0
	for step := 0; step < 100; step++ { // 100 × 5ms = 500ms
		c.advance(5 * time.Millisecond)
		for i := 0; i < 5; i++ {
			if b.Allow() {
				allowed++
			}
		}
	}

	// 500ms at 100/s is 50 tokens, plus the initial burst of 10.
	if allowed < 55 || allowed > 65 {
		t.Fatalf("%d requests allowed over 500ms at 100/s with a burst of 10, want about "+
			"60", allowed)
	}
}

// TestConcurrentCallersShareOneBucket keeps the accounting exact under load.
func TestConcurrentCallersShareOneBucket(t *testing.T) {
	const callers = 200

	base := runtime.NumGoroutine()

	c := newClock()
	b := NewBucket(10, 100, c.Now)

	var allowed atomic.Int64
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if b.Allow() {
				allowed.Add(1)
			}
		}()
	}
	close(start)
	wg.Wait()

	if got := allowed.Load(); got != 10 {
		t.Fatalf("%d of %d concurrent requests were allowed with no time elapsed, want 10",
			got, callers)
	}

	settle(t, "the callers to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
