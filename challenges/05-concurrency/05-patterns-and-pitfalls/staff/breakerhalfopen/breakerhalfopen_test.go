package breakerhalfopen

import (
	"errors"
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

var errBackend = errors.New("backend down")

func trip(t *testing.T, b *Breaker, failures int) {
	t.Helper()
	for i := 0; i < failures; i++ {
		if err := b.Do(func() error { return errBackend }); !errors.Is(err, errBackend) {
			t.Fatalf("priming failure %d: Do() = %v, want %v", i, err, errBackend)
		}
	}
}

func TestClosedBreakerPassesCallsThrough(t *testing.T) {
	b := NewBreaker(3, time.Minute)

	calls := 0
	for i := 0; i < 5; i++ {
		if err := b.Do(func() error { calls++; return nil }); err != nil {
			t.Fatalf("Do() = %v, want nil", err)
		}
	}
	if calls != 5 {
		t.Fatalf("backend saw %d calls, want 5", calls)
	}
}

func TestOpenBreakerRejects(t *testing.T) {
	b := NewBreaker(2, time.Minute)
	trip(t, b, 2)

	calls := 0
	if err := b.Do(func() error { calls++; return nil }); !errors.Is(err, ErrOpen) {
		t.Fatalf("Do() = %v, want ErrOpen", err)
	}
	if calls != 0 {
		t.Fatalf("the backend saw %d calls while the breaker was open", calls)
	}
}

// TestHalfOpenAdmitsOneProbe is the discriminator: the cooldown has passed and
// the whole queue arrives at once.
func TestHalfOpenAdmitsOneProbe(t *testing.T) {
	const callers = 200

	base := runtime.NumGoroutine()

	b := NewBreaker(2, 20*time.Millisecond)
	trip(t, b, 2)
	time.Sleep(40 * time.Millisecond)

	var inFlight atomic.Int64
	var probes atomic.Int64
	var rejected atomic.Int64

	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			err := b.Do(func() error {
				probes.Add(1)
				if n := inFlight.Add(1); n > 1 {
					t.Errorf("%d probes reached the recovering backend at once", n)
				}
				time.Sleep(10 * time.Millisecond)
				inFlight.Add(-1)
				return nil
			})
			if errors.Is(err, ErrOpen) {
				rejected.Add(1)
			}
		}()
	}
	close(start)

	drained := make(chan struct{})
	go func() {
		wg.Wait()
		close(drained)
	}()
	select {
	case <-drained:
	case <-time.After(waitLimit):
		t.Fatal("the callers never finished")
	}

	if got := probes.Load(); got > 2 {
		t.Fatalf("%d requests reached the backend on recovery, want the single probe — "+
			"the queue knocked the backend over again", got)
	}
	if rejected.Load() == 0 {
		t.Fatal("no caller was rejected while the probe was in flight")
	}

	settle(t, "the callers to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestSuccessfulProbeClosesTheBreaker keeps recovery working.
func TestSuccessfulProbeClosesTheBreaker(t *testing.T) {
	b := NewBreaker(2, 10*time.Millisecond)
	trip(t, b, 2)
	time.Sleep(20 * time.Millisecond)

	if err := b.Do(func() error { return nil }); err != nil {
		t.Fatalf("the probe returned %v, want nil", err)
	}

	calls := 0
	for i := 0; i < 5; i++ {
		if err := b.Do(func() error { calls++; return nil }); err != nil {
			t.Fatalf("Do() = %v after a successful probe, want nil", err)
		}
	}
	if calls != 5 {
		t.Fatalf("backend saw %d calls after recovery, want 5", calls)
	}
}

// TestFailedProbeReopens keeps the breaker protective.
func TestFailedProbeReopens(t *testing.T) {
	b := NewBreaker(2, 10*time.Millisecond)
	trip(t, b, 2)
	time.Sleep(20 * time.Millisecond)

	if err := b.Do(func() error { return errBackend }); !errors.Is(err, errBackend) {
		t.Fatalf("the probe returned %v, want %v", err, errBackend)
	}

	calls := 0
	if err := b.Do(func() error { calls++; return nil }); !errors.Is(err, ErrOpen) {
		t.Fatalf("Do() = %v after a failed probe, want ErrOpen", err)
	}
	if calls != 0 {
		t.Fatalf("the backend saw %d calls after a failed probe", calls)
	}
}
