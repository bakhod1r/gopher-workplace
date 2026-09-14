package workerleakbug

import (
	"sync/atomic"
	"testing"
	"time"
)

func waitFor(t *testing.T, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Stop did not return: the workers never left their loop")
	}
}

func TestStopReturns(t *testing.T) {
	p := NewPool(2)
	waitFor(t, p.Stop)
}

func TestJobsRunBeforeStop(t *testing.T) {
	p := NewPool(3)
	var n atomic.Int64
	for i := 0; i < 30; i++ {
		p.Submit(func() { n.Add(1) })
	}
	waitFor(t, p.Stop)
	if got := n.Load(); got != 30 {
		t.Errorf("ran %d jobs, want 30", got)
	}
}

func TestStopWithNoJobs(t *testing.T) {
	p := NewPool(4)
	waitFor(t, p.Stop)
}

func TestSingleWorker(t *testing.T) {
	p := NewPool(1)
	var n atomic.Int64
	p.Submit(func() { n.Add(1) })
	waitFor(t, p.Stop)
	if n.Load() != 1 {
		t.Errorf("ran %d jobs, want 1", n.Load())
	}
}
