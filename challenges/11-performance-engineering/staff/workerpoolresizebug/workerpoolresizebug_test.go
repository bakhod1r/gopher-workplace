package workerpoolresizebug

import (
	"sync"
	"testing"
	"time"
)

// waitFor runs f in a goroutine and fails the test if it has not returned
// within two seconds, so a pool that cannot make progress fails fast instead
// of hanging the run.
func waitFor(t *testing.T, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		f()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatalf("%s did not return within 2s — workers from an earlier size are still running and nothing can join them", what)
	}
}

// eventually polls until want is observed or the deadline passes.
func eventually(want int64, get func() int64) int64 {
	deadline := time.Now().Add(500 * time.Millisecond)
	for {
		got := get()
		if got == want || time.Now().After(deadline) {
			return got
		}
		time.Sleep(time.Millisecond)
	}
}

// TestFirstResizeStartsWorkers passes with the bug: there is nothing to stop
// on the first resize.
func TestFirstResizeStartsWorkers(t *testing.T) {
	p := NewPool(4)
	p.Resize(3)
	defer waitFor(t, "Shutdown", p.Shutdown)

	if got := eventually(3, p.Live); got != 3 {
		t.Errorf("Live = %d, want 3", got)
	}
}

func TestZeroWorkersIsAllowed(t *testing.T) {
	p := NewPool(4)
	p.Resize(0)
	if got := p.Live(); got != 0 {
		t.Errorf("Live = %d, want 0", got)
	}
	p.Resize(-1)
	if got := p.Live(); got != 0 {
		t.Errorf("Live after Resize(-1) = %d, want 0", got)
	}
}

func TestJobsRun(t *testing.T) {
	p := NewPool(8)
	p.Resize(2)
	defer waitFor(t, "Shutdown", p.Shutdown)

	var wg sync.WaitGroup
	wg.Add(5)
	for i := 0; i < 5; i++ {
		p.Submit(func() { wg.Done() })
	}
	waitFor(t, "the submitted jobs", wg.Wait)
	if got := eventually(5, p.Done); got != 5 {
		t.Errorf("Done = %d, want 5", got)
	}
}

func TestShrinkingLeavesTheRequestedSize(t *testing.T) {
	p := NewPool(4)
	p.Resize(4)
	waitFor(t, "Resize(1)", func() { p.Resize(1) })
	defer waitFor(t, "Shutdown", p.Shutdown)

	if got := eventually(1, p.Live); got != 1 {
		t.Errorf("Live after Resize(4) then Resize(1) = %d, want 1 — the workers from the previous size were never stopped", got)
	}
}

// TestRepeatedResizesDoNotAccumulate is the staff dial: the live worker count
// must track the requested size, not the sum of every size ever requested.
func TestRepeatedResizesDoNotAccumulate(t *testing.T) {
	p := NewPool(4)
	sizes := []int{2, 5, 3, 8, 1, 4}
	for _, n := range sizes {
		size := n
		waitFor(t, "Resize", func() { p.Resize(size) })
		if got := eventually(int64(size), p.Live); got != int64(size) {
			t.Fatalf("Live after Resize(%d) = %d, want %d — every resize starts new workers without retiring the old ones", size, got, size)
		}
	}
	defer waitFor(t, "Shutdown", p.Shutdown)
}

func TestShutdownStopsEveryWorker(t *testing.T) {
	p := NewPool(4)
	p.Resize(3)
	waitFor(t, "Resize(2)", func() { p.Resize(2) })
	waitFor(t, "Shutdown", p.Shutdown)

	if got := eventually(0, p.Live); got != 0 {
		t.Errorf("Live after Shutdown = %d, want 0 — workers orphaned by a resize outlive the pool", got)
	}
}
