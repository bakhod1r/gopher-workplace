package tickerctx

import (
	"context"
	"runtime"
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

// pollWithin runs Poll in the background under a hard bound.
func pollWithin(t *testing.T, ctx context.Context, interval time.Duration, check func()) int {
	t.Helper()
	done := make(chan int, 1)
	go func() { done <- Poll(ctx, interval, check) }()
	select {
	case n := <-done:
		return n
	case <-time.After(waitLimit):
		t.Fatal("Poll never returned — the health poller keeps the process alive past " +
			"its grace period")
		return 0
	}
}

func TestPollChecksUntilTheDeadline(t *testing.T) {
	var checks atomic.Int64

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	defer cancel()

	got := pollWithin(t, ctx, 10*time.Millisecond, func() { checks.Add(1) })

	if got == 0 {
		t.Fatal("Poll made no checks at all")
	}
	if int64(got) != checks.Load() {
		t.Fatalf("Poll reported %d checks, check ran %d times", got, checks.Load())
	}
}

// TestCancelStopsThePoller is the discriminator: the shutdown arrives while the
// poller is between ticks.
func TestCancelStopsThePoller(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	var checks atomic.Int64
	done := make(chan int, 1)
	go func() { done <- Poll(ctx, time.Millisecond, func() { checks.Add(1) }) }()

	settle(t, "the poller to run a few checks", func() bool { return checks.Load() >= 3 })
	cancel()

	select {
	case <-done:
	case <-time.After(waitLimit):
		t.Fatal("the poller ignored the cancellation and is still probing a dependency " +
			"the operator is taking down")
	}

	after := checks.Load()
	time.Sleep(30 * time.Millisecond)
	if got := checks.Load(); got != after {
		t.Fatalf("the poller ran %d more checks after returning", got-after)
	}
}

// TestFleetOfPollersDrains applies the pressure: every poller in the process
// must stop when the shutdown starts.
func TestFleetOfPollersDrains(t *testing.T) {
	const pollers = 300

	base := runtime.NumGoroutine()

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan int, pollers)
	for i := 0; i < pollers; i++ {
		go func() { done <- Poll(ctx, time.Millisecond, func() {}) }()
	}

	time.Sleep(20 * time.Millisecond)
	cancel()

	for i := 0; i < pollers; i++ {
		select {
		case <-done:
		case <-time.After(waitLimit):
			t.Fatalf("poller %d never stopped", i)
		}
	}

	settle(t, "the pollers to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestAlreadyCancelledContextPollsNothing pins the degenerate case.
func TestAlreadyCancelledContextPollsNothing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if got := pollWithin(t, ctx, time.Millisecond, func() {}); got != 0 {
		t.Fatalf("Poll made %d checks on a cancelled context, want 0", got)
	}
}
