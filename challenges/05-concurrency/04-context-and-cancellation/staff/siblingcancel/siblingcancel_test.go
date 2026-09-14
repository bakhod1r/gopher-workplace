package siblingcancel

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
	}
	t.Fatalf("timed out waiting for %s", what)
}

var errShard = errors.New("shard refused the query")

// runAllWithin calls RunAll under a hard bound.
func runAllWithin(t *testing.T, ctx context.Context, shards int, work func(context.Context, int) error) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- RunAll(ctx, shards, work) }()
	select {
	case err := <-done:
		return err
	case <-time.After(waitLimit):
		t.Fatal("RunAll never returned — the healthy shards kept working for a response " +
			"that was already an error")
		return nil
	}
}

func TestRunAllSucceeds(t *testing.T) {
	var ran atomic.Int64

	err := runAllWithin(t, context.Background(), 8, func(ctx context.Context, shard int) error {
		ran.Add(1)
		return nil
	})

	if err != nil {
		t.Fatalf("RunAll() = %v, want nil", err)
	}
	if got := ran.Load(); got != 8 {
		t.Fatalf("ran %d shards, want 8", got)
	}
}

func TestRunAllReportsTheError(t *testing.T) {
	err := runAllWithin(t, context.Background(), 4, func(ctx context.Context, shard int) error {
		if shard == 2 {
			return errShard
		}
		return nil
	})

	if !errors.Is(err, errShard) {
		t.Fatalf("RunAll() = %v, want %v", err, errShard)
	}
}

// TestFirstFailureStopsTheSiblings is the discriminator: one shard fails at
// once, and the others would otherwise run for a very long time.
func TestFirstFailureStopsTheSiblings(t *testing.T) {
	const shards = 32

	base := runtime.NumGoroutine()

	var stopped atomic.Int64
	err := runAllWithin(t, context.Background(), shards, func(ctx context.Context, shard int) error {
		if shard == 0 {
			return errShard
		}
		<-ctx.Done()
		stopped.Add(1)
		return ctx.Err()
	})

	if !errors.Is(err, errShard) {
		t.Fatalf("RunAll() = %v, want %v — the first failure is the operation's result",
			err, errShard)
	}
	if got := stopped.Load(); got != shards-1 {
		t.Fatalf("%d of %d sibling shards were stopped", got, shards-1)
	}

	settle(t, "the shard workers to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestCallerCancellationStillReachesTheShards keeps the parent in the chain.
func TestCallerCancellationStillReachesTheShards(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	var started atomic.Int64
	done := make(chan error, 1)
	go func() {
		done <- RunAll(ctx, 16, func(ctx context.Context, shard int) error {
			started.Add(1)
			<-ctx.Done()
			return ctx.Err()
		})
	}()

	settle(t, "the shards to start", func() bool { return started.Load() == 16 })
	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("RunAll() = %v, want Canceled", err)
		}
	case <-time.After(waitLimit):
		t.Fatal("the shards ignored the caller's cancellation")
	}
}
