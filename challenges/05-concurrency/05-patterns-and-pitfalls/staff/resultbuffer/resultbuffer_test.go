package resultbuffer

import (
	"errors"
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
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestFirstReturnsAnAnswer(t *testing.T) {
	got, err := First(4, func(shard int) (int, error) { return shard + 1, nil })
	if err != nil {
		t.Fatalf("First() = %v, want nil error", err)
	}
	if got < 1 || got > 4 {
		t.Fatalf("First() = %d, want one of the shards' answers", got)
	}
}

func TestFastestAnswerWins(t *testing.T) {
	got, err := First(4, func(shard int) (int, error) {
		if shard != 2 {
			time.Sleep(50 * time.Millisecond)
		}
		return shard, nil
	})

	if err != nil {
		t.Fatalf("First() = %v, want nil error", err)
	}
	if got != 2 {
		t.Fatalf("First() = %d, want 2 — the fastest shard's answer", got)
	}
}

func TestErrorsArePassedThrough(t *testing.T) {
	_, err := First(1, func(int) (int, error) { return 0, ErrRejected })
	if !errors.Is(err, ErrRejected) {
		t.Fatalf("First() = %v, want ErrRejected", err)
	}
}

// TestAbandonedProbesFinish is the discriminator: the losing probes must be
// released, not parked on a send nobody will receive.
func TestAbandonedProbesFinish(t *testing.T) {
	const shards = 8

	base := runtime.NumGoroutine()

	var finished atomic.Int64
	if _, err := First(shards, func(shard int) (int, error) {
		defer finished.Add(1)
		if shard != 0 {
			time.Sleep(10 * time.Millisecond)
		}
		return shard, nil
	}); err != nil {
		t.Fatalf("First() = %v, want nil error", err)
	}

	settle(t, "every probe to finish",
		func() bool { return finished.Load() == shards })

	settle(t, "the probe goroutines to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestRequestsDoNotAccumulateGoroutines is the resource ceiling: this runs on
// every request.
func TestRequestsDoNotAccumulateGoroutines(t *testing.T) {
	const requests, shards = 2_000, 8

	base := runtime.NumGoroutine()

	for i := 0; i < requests; i++ {
		if _, err := First(shards, func(shard int) (int, error) { return shard, nil }); err != nil {
			t.Fatalf("request %d: First() = %v", i, err)
		}
	}

	settle(t, "the abandoned probes to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
