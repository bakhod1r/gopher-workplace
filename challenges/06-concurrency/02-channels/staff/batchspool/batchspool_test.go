package batchspool

import (
	"runtime"
	"strconv"
	"testing"
	"time"
)

func docs(n, buf int) <-chan Doc {
	ch := make(chan Doc, buf)
	go func() {
		defer close(ch)
		for i := 0; i < n; i++ {
			ch <- Doc{ID: "doc-" + strconv.Itoa(i), Body: "body"}
		}
	}()
	return ch
}

func waitGoroutines(t *testing.T, limit int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if runtime.NumGoroutine() <= limit {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("%d goroutines still running, want <= %d", runtime.NumGoroutine(), limit)
}

// collectHeld keeps every batch it receives, exactly as the indexer does.
func collectHeld(t *testing.T, out <-chan []Doc) [][]Doc {
	t.Helper()
	var held [][]Doc
	done := make(chan struct{})
	go func() {
		defer close(done)
		for b := range out {
			held = append(held, b)
		}
	}()
	select {
	case <-done:
		return held
	case <-time.After(10 * time.Second):
		t.Fatal("out was never closed")
		return nil
	}
}

func TestBatchShapes(t *testing.T) {
	cases := []struct {
		name      string
		n         int
		size      int
		wantSizes []int
	}{
		{"exact_multiple", 4, 2, []int{2, 2}},
		{"with_remainder", 5, 2, []int{2, 2, 1}},
		{"single_doc", 1, 4, []int{1}},
		{"size_one", 3, 1, []int{1, 1, 1}},
		{"size_clamped", 3, 0, []int{1, 1, 1}},
		{"size_negative", 3, -5, []int{1, 1, 1}},
		{"size_larger_than_input", 3, 100, []int{3}},
		{"no_docs", 0, 4, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			base := runtime.NumGoroutine()
			out := make(chan []Doc, 4)
			go Batch(docs(tc.n, 8), out, tc.size)
			held := collectHeld(t, out)

			if len(held) != len(tc.wantSizes) {
				t.Fatalf("received %d batches, want %d", len(held), len(tc.wantSizes))
			}
			for i, want := range tc.wantSizes {
				if len(held[i]) != want {
					t.Errorf("batch %d has %d docs, want %d", i, len(held[i]), want)
				}
			}
			waitGoroutines(t, base+2)
		})
	}
}

// TestHeldBatchesKeepTheirContents is the ownership contract: the indexer holds
// on to every batch it was handed, and each must still contain the documents it
// was sent — not the documents of some later batch.
func TestHeldBatchesKeepTheirContents(t *testing.T) {
	const n, size = 2000, 4
	base := runtime.NumGoroutine()
	out := make(chan []Doc, 8)
	go Batch(docs(n, 32), out, size)

	held := collectHeld(t, out)
	if want := n / size; len(held) != want {
		t.Fatalf("received %d batches, want %d", len(held), want)
	}

	next := 0
	for i, b := range held {
		for j, d := range b {
			want := "doc-" + strconv.Itoa(next)
			if d.ID != want {
				t.Fatalf("batch %d, doc %d = %q, want %q — held batches were overwritten by later ones",
					i, j, d.ID, want)
			}
			next++
		}
	}
	if next != n {
		t.Errorf("held %d documents in total, want %d", next, n)
	}
	waitGoroutines(t, base+2)
}

// TestBatchesDoNotShareStorage checks the batches are independent objects: a
// consumer that sorts or rewrites one batch must not disturb another.
func TestBatchesDoNotShareStorage(t *testing.T) {
	const n, size = 64, 4
	out := make(chan []Doc, 4)
	go Batch(docs(n, 8), out, size)
	held := collectHeld(t, out)

	if len(held) < 2 {
		t.Fatalf("received %d batches, want at least 2", len(held))
	}
	// The indexer rewrites the first batch in place, as a retry would.
	for i := range held[0] {
		held[0][i].ID = "rewritten"
	}
	for i, d := range held[1] {
		if d.ID == "rewritten" {
			t.Fatalf("batch 1 doc %d changed when batch 0 was rewritten — the batches share a backing array", i)
		}
	}
}

// TestScaleAndGoroutineCeiling batches 100k documents with a bounded goroutine
// count and a held-batch check at the end.
func TestScaleAndGoroutineCeiling(t *testing.T) {
	const n, size = 100_000, 50
	base := runtime.NumGoroutine()
	out := make(chan []Doc, 16)
	go Batch(docs(n, 256), out, size)

	var held [][]Doc
	peak, i := 0, 0
	for b := range out {
		held = append(held, b)
		if i%64 == 0 {
			if g := runtime.NumGoroutine(); g > peak {
				peak = g
			}
		}
		i++
	}

	if want := n / size; len(held) != want {
		t.Fatalf("received %d batches, want %d", len(held), want)
	}
	// Spot-check held batches from across the run.
	for _, idx := range []int{0, len(held) / 2, len(held) - 1} {
		first := held[idx][0].ID
		want := "doc-" + strconv.Itoa(idx*size)
		if first != want {
			t.Errorf("batch %d starts at %q, want %q", idx, first, want)
		}
	}
	if limit := base + 4; peak > limit {
		t.Errorf("peak goroutines = %d, want <= %d", peak, limit)
	}
	waitGoroutines(t, base+2)
}

// TestAllocationBudget grades the batcher: one backing array per batch handed
// over, and nothing per document.
func TestAllocationBudget(t *testing.T) {
	const n, size = 4000, 50
	avg := testing.AllocsPerRun(10, func() {
		in := make(chan Doc, 128)
		go func() {
			defer close(in)
			for i := 0; i < n; i++ {
				in <- Doc{ID: "doc", Body: "body"}
			}
		}()
		out := make(chan []Doc, 16)
		go Batch(in, out, size)
		for range out {
		}
	})
	// n/size batches, each one slice, plus the channels and goroutines.
	if limit := float64(n/size) + 40; avg > limit {
		t.Errorf("%.0f allocations per run, want <= %.0f — the batcher must allocate per batch, not per document", avg, limit)
	}
}
