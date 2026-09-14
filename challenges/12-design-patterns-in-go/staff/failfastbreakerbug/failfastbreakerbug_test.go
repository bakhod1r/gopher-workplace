package failfastbreakerbug

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var errUpstream = errors.New("upstream down")

// clock is a manual clock the tests advance by hand.
type clock struct {
	mu sync.Mutex
	t  time.Time
}

func newClock() *clock { return &clock{t: time.Unix(0, 0)} }

func (c *clock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *clock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

func breaker(threshold int, cooldown time.Duration) (*Breaker, *clock) {
	b := New(threshold, cooldown)
	c := newClock()
	b.SetClock(c.now)
	return b, c
}

func failing() error { return errUpstream }
func ok() error      { return nil }

func TestClosedBreakerCallsUpstream(t *testing.T) {
	b, _ := breaker(3, time.Minute)

	if err := b.Call(ok); err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if b.UpstreamCalls() != 1 {
		t.Errorf("UpstreamCalls = %d, want 1", b.UpstreamCalls())
	}
	if b.State() != Closed {
		t.Errorf("State = %v, want closed", b.State())
	}
}

func TestFailuresAreCounted(t *testing.T) {
	b, _ := breaker(5, time.Minute)

	b.Call(failing)
	b.Call(failing)

	if got := b.Failures(); got != 2 {
		t.Errorf("Failures = %d, want 2", got)
	}
	if b.State() != Closed {
		t.Errorf("State = %v, want closed below the threshold", b.State())
	}
}

func TestBreakerOpensAtTheThreshold(t *testing.T) {
	b, _ := breaker(3, time.Minute)

	for range 3 {
		if err := b.Call(failing); !errors.Is(err, errUpstream) {
			t.Fatalf("err = %v, want the upstream error", err)
		}
	}

	if b.State() != Open {
		t.Errorf("State = %v, want open after %d failures", b.State(), 3)
	}
}

func TestOpenBreakerDoesNotCallUpstream(t *testing.T) {
	b, _ := breaker(3, time.Minute)

	for range 3 {
		b.Call(failing)
	}
	before := b.UpstreamCalls()

	err := b.Call(failing)

	if !errors.Is(err, ErrOpen) {
		t.Errorf("err = %v, want ErrOpen", err)
	}
	if b.UpstreamCalls() != before {
		t.Errorf("UpstreamCalls = %d, want %d: an open breaker must not call the upstream", b.UpstreamCalls(), before)
	}
}

func TestSuccessResetsTheRun(t *testing.T) {
	b, _ := breaker(3, time.Minute)

	b.Call(failing)
	b.Call(failing)
	b.Call(ok)

	if got := b.Failures(); got != 0 {
		t.Errorf("Failures = %d, want 0 after a success", got)
	}

	b.Call(failing)
	if b.State() != Closed {
		t.Errorf("State = %v, want closed: the run restarted after the success", b.State())
	}
}

func TestCooldownMovesToHalfOpen(t *testing.T) {
	b, c := breaker(2, time.Minute)

	b.Call(failing)
	b.Call(failing)
	if b.State() != Open {
		t.Fatalf("State = %v, want open", b.State())
	}

	c.advance(time.Minute)

	if b.State() != HalfOpen {
		t.Errorf("State = %v, want half-open after the cooldown", b.State())
	}
}

func TestHalfOpenProbeSucceedsAndCloses(t *testing.T) {
	b, c := breaker(2, time.Minute)
	b.Call(failing)
	b.Call(failing)
	c.advance(time.Minute)

	if err := b.Call(ok); err != nil {
		t.Fatalf("probe err = %v, want nil", err)
	}
	if b.State() != Closed {
		t.Errorf("State = %v, want closed after a successful probe", b.State())
	}
	if b.Failures() != 0 {
		t.Errorf("Failures = %d, want 0", b.Failures())
	}
}

func TestHalfOpenProbeFailsAndReopens(t *testing.T) {
	b, c := breaker(2, time.Minute)
	b.Call(failing)
	b.Call(failing)
	c.advance(time.Minute)

	if err := b.Call(failing); !errors.Is(err, errUpstream) {
		t.Fatalf("probe err = %v, want the upstream error", err)
	}
	if b.State() != Open {
		t.Errorf("State = %v, want open after a failed probe", b.State())
	}
}

// The difficulty dial: under sustained failure the upstream must see a bounded
// number of calls, not one per request.
func TestSustainedFailureStopsReachingTheUpstream(t *testing.T) {
	const (
		threshold = 5
		requests  = 10_000
	)

	b, _ := breaker(threshold, time.Minute)

	var attempts atomic.Int64
	for range requests {
		b.Call(func() error {
			attempts.Add(1)
			return errUpstream
		})
	}

	if got := attempts.Load(); got != threshold {
		t.Errorf("the upstream was called %d times for %d requests, want %d: the breaker must open and stay open",
			got, requests, threshold)
	}
	if b.State() != Open {
		t.Errorf("State = %v, want open", b.State())
	}
}

// The second half of the dial: with a cooldown, sustained failure costs one
// probe per cooldown window — not one call per request.
func TestProbesAreRationedByTheCooldown(t *testing.T) {
	const (
		threshold = 3
		windows   = 4
		cooldown  = time.Minute
	)

	b, c := breaker(threshold, cooldown)

	var attempts atomic.Int64
	call := func() { b.Call(func() error { attempts.Add(1); return errUpstream }) }

	for range 1000 {
		call()
	}
	for range windows {
		c.advance(cooldown)
		for range 1000 {
			call()
		}
	}

	want := int64(threshold + windows) // the opening run, then one probe per window
	if got := attempts.Load(); got != want {
		t.Errorf("the upstream was called %d times, want %d", got, want)
	}
}

func TestConcurrentCalls(t *testing.T) {
	b, _ := breaker(10, time.Minute)

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 100 {
				b.Call(failing)
			}
		}()
	}
	wg.Wait()

	if b.State() != Open {
		t.Errorf("State = %v, want open", b.State())
	}
	if got := b.UpstreamCalls(); got > 64 {
		t.Errorf("UpstreamCalls = %d, want a bounded number under concurrency", got)
	}
}

func TestThresholdOfOne(t *testing.T) {
	b, _ := breaker(1, time.Minute)

	b.Call(failing)

	if b.State() != Open {
		t.Errorf("State = %v, want open after one failure", b.State())
	}
}
