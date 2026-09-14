package workerleakbug

import (
	"sort"
	"testing"
	"time"
)

// stopWithin runs p.Stop in a goroutine and fails if it does not return.
func stopWithin(t *testing.T, p *Pool, d time.Duration) []int {
	t.Helper()
	done := make(chan []int, 1)
	go func() { done <- p.Stop() }()
	select {
	case res := <-done:
		return res
	case <-time.After(d):
		t.Fatal("Stop did not return: the workers never observed the shutdown")
		return nil
	}
}

func TestStopReturns(t *testing.T) {
	p := NewPool(2, func(n int) int { return n * 2 })
	p.Submit(1)
	res := stopWithin(t, p, 2*time.Second)
	if len(res) != 1 || res[0] != 2 {
		t.Errorf("Stop = %v, want [2]", res)
	}
}

func TestAllJobsAreProcessed(t *testing.T) {
	p := NewPool(4, func(n int) int { return n * n })
	for i := 1; i <= 20; i++ {
		p.Submit(i)
	}
	res := stopWithin(t, p, 2*time.Second)
	if len(res) != 20 {
		t.Fatalf("got %d results, want 20", len(res))
	}
	sort.Ints(res)
	if res[0] != 1 || res[19] != 400 {
		t.Errorf("results span %d..%d, want 1..400", res[0], res[19])
	}
}

func TestStopWithNoJobs(t *testing.T) {
	p := NewPool(3, func(n int) int { return n })
	if res := stopWithin(t, p, 2*time.Second); len(res) != 0 {
		t.Errorf("Stop = %v, want no results", res)
	}
}

func TestSingleWorker(t *testing.T) {
	p := NewPool(1, func(n int) int { return n + 1 })
	p.Submit(1)
	p.Submit(2)
	res := stopWithin(t, p, 2*time.Second)
	sort.Ints(res)
	if len(res) != 2 || res[0] != 2 || res[1] != 3 {
		t.Errorf("Stop = %v, want [2 3]", res)
	}
}
