package stageclose

import (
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

func feed(n int) <-chan int {
	ch := make(chan int, n)
	for i := 0; i < n; i++ {
		ch <- i
	}
	close(ch)
	return ch
}

// collect drains the batches under a timeout.
func collect(t *testing.T, ch <-chan Batch) []Batch {
	t.Helper()
	done := make(chan []Batch, 1)
	go func() {
		var all []Batch
		for b := range ch {
			all = append(all, b)
		}
		done <- all
	}()
	select {
	case all := <-done:
		return all
	case <-time.After(waitLimit):
		t.Fatal("the batch stream never closed")
		return nil
	}
}

func TestBatcherForwardsEveryRecord(t *testing.T) {
	cases := []struct {
		name        string
		records     int
		size        int
		wantBatches int
	}{
		{"empty", 0, 3, 0},
		{"exact_fit", 6, 3, 2},
		{"one_short", 5, 3, 2},
		{"partial_only", 2, 3, 1},
		{"size_one", 4, 1, 4},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := collect(t, Batcher(feed(tc.records), tc.size))

			if len(got) != tc.wantBatches {
				t.Fatalf("got %d batches, want %d — the tail of the file was dropped",
					len(got), tc.wantBatches)
			}

			next := 0
			for _, b := range got {
				if len(b) == 0 || len(b) > tc.size {
					t.Fatalf("batch of size %d, want 1..%d", len(b), tc.size)
				}
				for _, v := range b {
					if v != next {
						t.Fatalf("record %d out of order: got %d", next, v)
					}
					next++
				}
			}
			if next != tc.records {
				t.Fatalf("forwarded %d records, want %d", next, tc.records)
			}
		})
	}
}

// TestLargeFileKeepsItsTail is the pressure test: a file whose length is not a
// multiple of the batch size, big enough that a dropped tail is the only
// difference between right and wrong.
func TestLargeFileKeepsItsTail(t *testing.T) {
	const records, size = 200_003, 64

	base := runtime.NumGoroutine()

	got := collect(t, Batcher(feed(records), size))

	total := 0
	for _, b := range got {
		total += len(b)
	}
	if total != records {
		t.Fatalf("forwarded %d records, want %d — %d records went missing at the end "+
			"of the file", total, records, records-total)
	}
	if want := records/size + 1; len(got) != want {
		t.Fatalf("got %d batches, want %d", len(got), want)
	}
	if last := got[len(got)-1]; len(last) != records%size {
		t.Fatalf("final batch has %d records, want %d", len(last), records%size)
	}

	settle(t, "the batcher to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
