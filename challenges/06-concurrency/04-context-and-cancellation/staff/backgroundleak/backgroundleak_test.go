package backgroundleak

import (
	"context"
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

// runFanout calls Fanout in the background and reports when it returned.
func runFanout(ctx context.Context, shards int, perShard time.Duration, work func(context.Context, int)) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		Fanout(ctx, shards, perShard, work)
	}()
	return done
}

func TestFanoutRunsEveryShard(t *testing.T) {
	var ran atomic.Int64

	done := runFanout(context.Background(), 8, time.Minute, func(ctx context.Context, shard int) {
		if ctx.Err() != nil {
			t.Errorf("shard %d started with a cancelled context", shard)
			return
		}
		ran.Add(1)
	})

	select {
	case <-done:
	case <-time.After(waitLimit):
		t.Fatal("Fanout never returned")
	}
	if got := ran.Load(); got != 8 {
		t.Fatalf("ran %d shards, want 8", got)
	}
}

func TestPerShardTimeoutStillApplies(t *testing.T) {
	var timedOut atomic.Int64

	done := runFanout(context.Background(), 4, 20*time.Millisecond, func(ctx context.Context, shard int) {
		<-ctx.Done()
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			timedOut.Add(1)
		}
	})

	select {
	case <-done:
	case <-time.After(waitLimit):
		t.Fatal("Fanout never returned")
	}
	if got := timedOut.Load(); got != 4 {
		t.Fatalf("%d shards hit their own timeout, want 4", got)
	}
}

// TestRequestCancellationReachesEveryShard is the discriminator: the request is
// abandoned while the shard workers are still running, well inside their own
// per-shard timeouts.
func TestRequestCancellationReachesEveryShard(t *testing.T) {
	const shards = 64

	base := runtime.NumGoroutine()

	ctx, cancel := context.WithCancel(context.Background())

	var started, stopped atomic.Int64
	done := runFanout(ctx, shards, time.Hour, func(ctx context.Context, shard int) {
		started.Add(1)
		<-ctx.Done()
		stopped.Add(1)
	})

	settle(t, "every shard worker to start",
		func() bool { return started.Load() == shards })

	cancel()

	select {
	case <-done:
	case <-time.After(waitLimit):
		t.Fatalf("Fanout did not return after the request was cancelled — %d of %d "+
			"workers are still running with nobody waiting for their results",
			shards-stopped.Load(), shards)
	}

	if got := stopped.Load(); got != shards {
		t.Fatalf("%d of %d workers noticed the cancellation", got, shards)
	}

	settle(t, "the workers to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestDeadlineOfTheRequestBoundsTheShards checks the same rule expressed as a
// deadline rather than an explicit cancel.
func TestDeadlineOfTheRequestBoundsTheShards(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()

	var deadlined atomic.Int64
	done := runFanout(ctx, 8, time.Hour, func(ctx context.Context, shard int) {
		<-ctx.Done()
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			deadlined.Add(1)
		}
	})

	select {
	case <-done:
	case <-time.After(waitLimit):
		t.Fatal("Fanout outlived the request's deadline")
	}
	if got := deadlined.Load(); got != 8 {
		t.Fatalf("%d of 8 workers saw the request deadline", got)
	}
}
