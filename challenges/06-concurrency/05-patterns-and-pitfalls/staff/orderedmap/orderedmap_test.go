package orderedmap

import (
	"fmt"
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

func pages(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

// collect drains the stream under a hard bound.
func collect(t *testing.T, ch <-chan string) []string {
	t.Helper()
	done := make(chan []string, 1)
	go func() {
		var got []string
		for v := range ch {
			got = append(got, v)
		}
		done <- got
	}()
	select {
	case got := <-done:
		return got
	case <-time.After(waitLimit):
		t.Fatal("the document never completed")
		return nil
	}
}

func TestStreamEmitsEveryPageInOrder(t *testing.T) {
	for _, n := range []int{0, 1, 50} {
		got := collect(t, Stream(pages(n), 4, func(p int) string {
			return fmt.Sprintf("page-%d", p)
		}))

		if len(got) != n {
			t.Fatalf("n=%d: got %d pages, want %d", n, len(got), n)
		}
		for i, v := range got {
			if want := fmt.Sprintf("page-%d", i); v != want {
				t.Fatalf("n=%d: position %d holds %q, want %q — the PDF has its pages "+
					"shuffled", n, i, v, want)
			}
		}
	}
}

// TestUnevenRenderTimesKeepOrder is the discriminator: early pages are slow and
// late ones are fast, so completion order and page order disagree.
func TestUnevenRenderTimesKeepOrder(t *testing.T) {
	const n = 200

	got := collect(t, Stream(pages(n), 8, func(p int) string {
		if p < 16 {
			time.Sleep(10 * time.Millisecond)
		}
		return fmt.Sprintf("page-%d", p)
	}))

	if len(got) != n {
		t.Fatalf("got %d pages, want %d", len(got), n)
	}
	for i, v := range got {
		if want := fmt.Sprintf("page-%d", i); v != want {
			t.Fatalf("position %d holds %q, want %q — the pages arrived in completion "+
				"order", i, v, want)
		}
	}
}

// TestRenderingIsConcurrent keeps the point of the design: order on the output,
// concurrency in the work.
func TestRenderingIsConcurrent(t *testing.T) {
	const n, workers = 64, 8

	var inFlight atomic.Int64
	var peak atomic.Int64

	got := collect(t, Stream(pages(n), workers, func(p int) string {
		cur := inFlight.Add(1)
		for {
			old := peak.Load()
			if cur <= old || peak.CompareAndSwap(old, cur) {
				break
			}
		}
		time.Sleep(time.Millisecond)
		inFlight.Add(-1)
		return fmt.Sprintf("page-%d", p)
	}))

	if len(got) != n {
		t.Fatalf("got %d pages, want %d", len(got), n)
	}
	if peak.Load() < 2 {
		t.Fatalf("peak concurrency was %d — the pages were rendered one at a time",
			peak.Load())
	}
	if peak.Load() > int64(workers) {
		t.Fatalf("peak concurrency was %d, above the %d workers asked for",
			peak.Load(), workers)
	}
}

// TestLongDocumentLeavesNothingRunning applies the pressure.
func TestLongDocumentLeavesNothingRunning(t *testing.T) {
	const n = 20_000

	base := runtime.NumGoroutine()

	got := collect(t, Stream(pages(n), 16, func(p int) string {
		return fmt.Sprintf("page-%d", p)
	}))

	if len(got) != n {
		t.Fatalf("got %d pages, want %d", len(got), n)
	}
	for i := range got {
		if want := fmt.Sprintf("page-%d", i); got[i] != want {
			t.Fatalf("position %d holds %q, want %q", i, got[i], want)
		}
	}

	settle(t, "the renderers to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
