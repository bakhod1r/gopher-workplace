package cancelmidloop

import (
	"context"
	"errors"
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

func docs(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

func TestReindexProcessesEveryDocument(t *testing.T) {
	for _, n := range []int{0, 1, 1_000} {
		applied := 0
		got, err := Reindex(context.Background(), docs(n), func(int) { applied++ })
		if err != nil {
			t.Fatalf("n=%d: Reindex() err = %v, want nil", n, err)
		}
		if got != n || applied != n {
			t.Fatalf("n=%d: processed %d (applied %d), want %d", n, got, applied, n)
		}
	}
}

func TestAlreadyCancelledContextDoesNothing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	applied := 0
	got, err := Reindex(ctx, docs(100), func(int) { applied++ })

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Reindex() err = %v, want Canceled", err)
	}
	if got != 0 || applied != 0 {
		t.Fatalf("processed %d documents (applied %d) on a cancelled context", got, applied)
	}
}

// TestCancelStopsTheRunPromptly is the discriminator: the operator cancels a
// long reindex a hundred documents in.
func TestCancelStopsTheRunPromptly(t *testing.T) {
	const total, cancelAt = 1_000_000, 100

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	applied := 0
	got, err := Reindex(ctx, docs(total), func(int) {
		applied++
		if applied == cancelAt {
			cancel()
		}
	})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Reindex() err = %v, want Canceled", err)
	}
	if got > cancelAt+16 {
		t.Fatalf("processed %d documents after being cancelled at %d — the operator's "+
			"cancel is only read once, before the work starts", got, cancelAt)
	}
	if got < cancelAt {
		t.Fatalf("processed %d documents, want at least %d", got, cancelAt)
	}
}

// TestDeadlineStopsALongRun applies the time ceiling: a run that would take
// minutes must end when its deadline passes.
func TestDeadlineStopsALongRun(t *testing.T) {
	const total = 20_000_000

	base := runtime.NumGoroutine()

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	done := make(chan struct{})
	var got int
	var err error
	go func() {
		defer close(done)
		got, err = Reindex(ctx, docs(total), func(int) {})
	}()

	select {
	case <-done:
	case <-time.After(waitLimit):
		t.Fatal("Reindex ran past its deadline")
	}

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Reindex() err = %v, want DeadlineExceeded", err)
	}
	if got == total {
		t.Fatal("the whole batch was processed although the deadline passed")
	}

	settle(t, "the reindex to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
