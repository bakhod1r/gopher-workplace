package falsesharingbug

import (
	"sync"
	"testing"
)

func TestSingleWorkerSequential(t *testing.T) {
	c := New(1)
	for i := 0; i < 100; i++ {
		c.Add(0, 1)
	}
	if c.Total() != 100 {
		t.Errorf("Total = %d, want 100", c.Total())
	}
}

func TestResetClearsEverything(t *testing.T) {
	c := New(3)
	c.Add(0, 5)
	c.Reset()
	if c.Total() != 0 {
		t.Errorf("Total after Reset = %d, want 0", c.Total())
	}
}

func TestEachWorkerOwnsItsCell(t *testing.T) {
	c := New(4)
	c.Add(2, 7)
	got := c.PerWorker()
	want := []uint64{0, 0, 7, 0}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("PerWorker = %v, want %v — worker 2's credit did not land in worker 2's cell", got, want)
		}
	}
}

func TestEveryWorkerAccumulatesSeparately(t *testing.T) {
	c := New(4)
	for w := 0; w < 4; w++ {
		for i := 0; i < 10; i++ {
			c.Add(w, 1)
		}
	}
	for w, v := range c.PerWorker() {
		if v != 10 {
			t.Errorf("PerWorker[%d] = %d, want 10 — the workers shared one slot", w, v)
		}
	}
}

func TestConcurrentTotalIsExact(t *testing.T) {
	const workers, perWorker = 8, 200000
	c := New(workers)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < perWorker; i++ {
				c.Add(w, 1)
			}
		}(w)
	}
	wg.Wait()
	want := uint64(workers * perWorker)
	if got := c.Total(); got != want {
		t.Errorf("Total = %d, want %d — %d increments were lost to unsynchronised writes on a shared slot", got, want, want-got)
	}
	for w, v := range c.PerWorker() {
		if v != perWorker {
			t.Errorf("PerWorker[%d] = %d, want %d", w, v, perWorker)
		}
	}
}

func TestZeroWorkers(t *testing.T) {
	c := New(0)
	if c.Total() != 0 || len(c.PerWorker()) != 0 {
		t.Errorf("empty Counters is not empty")
	}
}
