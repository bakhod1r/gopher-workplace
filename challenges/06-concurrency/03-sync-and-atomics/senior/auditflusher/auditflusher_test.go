package auditflusher

import (
	"runtime"
	"testing"
	"time"
)

// await spins until cond holds, failing the test instead of hanging forever.
func await(t *testing.T, cond func() bool, what string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("timed out waiting for %s", what)
}

// call runs fn with a deadline so a leaked lock fails the test instead of
// hanging it.
func call(t *testing.T, what string, fn func() int) int {
	t.Helper()
	out := make(chan int, 1)
	go func() { out <- fn() }()
	select {
	case v := <-out:
		return v
	case <-time.After(3 * time.Second):
		t.Fatalf("%s deadlocked: an earlier call did not release the mutex", what)
		return 0
	}
}

func TestFlush(t *testing.T) {
	cases := []struct {
		name        string
		records     []string
		flushes     int
		wantFirst   int
		wantFlushed int
		wantBatches int
	}{
		{"single_record", []string{"login"}, 1, 1, 1, 1},
		{"three_records", []string{"a", "b", "c"}, 1, 3, 3, 1},
		{"empty_buffer", nil, 1, 0, 0, 0},
		{"flush_twice", []string{"a"}, 2, 1, 1, 1},
		{"empty_then_empty", nil, 3, 0, 0, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := NewFlusher()
			for _, r := range tc.records {
				f.Record(r)
			}
			first := call(t, "Flush", f.Flush)
			if first != tc.wantFirst {
				t.Fatalf("first Flush() = %d, want %d", first, tc.wantFirst)
			}
			for i := 1; i < tc.flushes; i++ {
				call(t, "Flush", f.Flush)
			}
			if got := call(t, "Flushed", f.Flushed); got != tc.wantFlushed {
				t.Errorf("Flushed() = %d, want %d", got, tc.wantFlushed)
			}
			if got := call(t, "Batches", f.Batches); got != tc.wantBatches {
				t.Errorf("Batches() = %d, want %d", got, tc.wantBatches)
			}
		})
	}
}

// TestFlusherUsableAfterEmptyTick is the regression test: the ticker fires on
// an idle service, and the next record must still be buffered.
func TestFlusherUsableAfterEmptyTick(t *testing.T) {
	f := NewFlusher()
	if n := f.Flush(); n != 0 {
		t.Fatalf("Flush() on empty buffer = %d, want 0", n)
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		f.Record("login")
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Record deadlocked after an empty flush")
	}

	if got := f.Buffered(); got != 1 {
		t.Errorf("Buffered() = %d, want 1", got)
	}
}

// TestTickerAndTrafficTogether mixes empty and non-empty flushes with live
// recording.
func TestTickerAndTrafficTogether(t *testing.T) {
	const (
		records = 500
		ticks   = 500
	)
	f := NewFlusher()

	start := make(chan struct{})
	finished := make(chan struct{}, 2)
	go func() {
		<-start
		for i := 0; i < records; i++ {
			f.Record("evt")
		}
		finished <- struct{}{}
	}()
	go func() {
		<-start
		for i := 0; i < ticks; i++ {
			f.Flush()
		}
		finished <- struct{}{}
	}()
	close(start)

	got := 0
	await(t, func() bool {
		for {
			select {
			case <-finished:
				got++
			default:
				return got == 2
			}
		}
	}, "the recorder and the ticker to finish")

	f.Flush()
	if total := f.Flushed(); total != records {
		t.Errorf("Flushed() = %d, want %d", total, records)
	}
	if got := f.Buffered(); got != 0 {
		t.Errorf("Buffered() = %d, want 0", got)
	}
}
