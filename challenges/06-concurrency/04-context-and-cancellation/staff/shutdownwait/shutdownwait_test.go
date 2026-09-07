package shutdownwait

import (
	"context"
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

// stopWithin runs Stop under a hard bound.
func stopWithin(t *testing.T, w *Writer) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		w.Stop()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(waitLimit):
		t.Fatal("Stop never returned")
	}
}

func TestStopOnAnIdleWriter(t *testing.T) {
	w := NewWriter()
	stopWithin(t, w)

	if got := w.Flushed(); got != 0 {
		t.Fatalf("Flushed() = %d, want 0", got)
	}
}

// TestStopWaitsForInFlightFlushes is the discriminator: the process is exiting
// while an accepted record is still being written.
func TestStopWaitsForInFlightFlushes(t *testing.T) {
	w := NewWriter()

	started := make(chan struct{})
	w.Accept(func(ctx context.Context) {
		close(started)
		time.Sleep(50 * time.Millisecond)
	})
	<-started

	stopWithin(t, w)

	if got := w.Flushed(); got != 1 {
		t.Fatalf("Flushed() = %d, want 1 — Stop returned while an acknowledged record "+
			"was still being written, and the process exited under it", got)
	}
}

// TestStopWaitsForEveryAcceptedRecord applies the pressure at shutdown scale.
func TestStopWaitsForEveryAcceptedRecord(t *testing.T) {
	const records = 2_000

	base := runtime.NumGoroutine()

	w := NewWriter()
	for i := 0; i < records; i++ {
		w.Accept(func(ctx context.Context) {
			runtime.Gosched()
		})
	}

	stopWithin(t, w)

	if got := w.Flushed(); got != records {
		t.Fatalf("Flushed() = %d, want %d — %d acknowledged records were lost on "+
			"shutdown", got, records, records-got)
	}

	settle(t, "the flushers to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestStopCancelsTheFlushContext keeps the other half: a flush that watches the
// writer's context still learns that the shutdown started.
func TestStopCancelsTheFlushContext(t *testing.T) {
	w := NewWriter()

	started := make(chan struct{})
	noticed := make(chan struct{})
	w.Accept(func(ctx context.Context) {
		close(started)
		<-ctx.Done()
		close(noticed)
	})
	<-started

	stopWithin(t, w)

	select {
	case <-noticed:
	case <-time.After(waitLimit):
		t.Fatal("the flush never saw the shutdown — Stop must cancel as well as wait")
	}
	if got := w.Flushed(); got != 1 {
		t.Fatalf("Flushed() = %d, want 1", got)
	}
}
