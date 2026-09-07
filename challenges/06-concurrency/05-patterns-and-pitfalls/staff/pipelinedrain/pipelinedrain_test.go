package pipelinedrain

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

// reader is the legacy upstream: it sends every record and closes, and it knows
// nothing about cancellation. done is closed when it has finished.
func reader(n int) (<-chan int, <-chan struct{}) {
	ch := make(chan int)
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer close(ch)
		for i := 0; i < n; i++ {
			ch <- i
		}
	}()
	return ch, done
}

func TestFilterForwardsMatchingRecords(t *testing.T) {
	in, readerDone := reader(10)

	out := Filter(context.Background(), in, func(r int) bool { return r%2 == 0 })

	var got []int
	for v := range out {
		got = append(got, v)
	}

	if len(got) != 5 {
		t.Fatalf("got %d records, want 5 (%v)", len(got), got)
	}
	for i, v := range got {
		if want := i * 2; v != want {
			t.Fatalf("record %d = %d, want %d", i, v, want)
		}
	}

	select {
	case <-readerDone:
	case <-time.After(waitLimit):
		t.Fatal("the reader never finished")
	}
}

// TestCancelledStageLetsTheReaderFinish is the discriminator: the import is
// cancelled while the legacy reader still has records to send.
func TestCancelledStageLetsTheReaderFinish(t *testing.T) {
	const records = 10_000

	base := runtime.NumGoroutine()

	ctx, cancel := context.WithCancel(context.Background())
	in, readerDone := reader(records)

	out := Filter(ctx, in, func(int) bool { return true })

	for i := 0; i < 5; i++ {
		<-out
	}
	cancel()

	select {
	case <-out:
	case <-time.After(waitLimit):
	}

	settle(t, "the stage to close its output", func() bool {
		_, open := <-out
		return !open
	})

	select {
	case <-readerDone:
	case <-time.After(waitLimit):
		t.Fatal("the reader is still parked on a send — the cancelled stage walked away " +
			"and left it holding the open file")
	}

	settle(t, "the pipeline to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestManyCancelledImportsLeakNothing applies the pressure: imports are started
// and abandoned constantly.
func TestManyCancelledImportsLeakNothing(t *testing.T) {
	const imports, records = 300, 1_000

	base := runtime.NumGoroutine()

	var finished atomic.Int64
	for i := 0; i < imports; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		in, readerDone := reader(records)

		out := Filter(ctx, in, func(int) bool { return true })
		<-out
		cancel()

		for range out {
		}

		select {
		case <-readerDone:
			finished.Add(1)
		case <-time.After(waitLimit):
			t.Fatalf("import %d: the reader never finished", i)
		}
	}

	if got := finished.Load(); got != imports {
		t.Fatalf("%d of %d readers finished", got, imports)
	}

	settle(t, "the pipelines to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
