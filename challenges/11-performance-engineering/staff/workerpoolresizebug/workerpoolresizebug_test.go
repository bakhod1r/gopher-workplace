package workerpoolresizebug

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// closeWithin closes p and fails if the workers do not all stop in time.
func closeWithin(t *testing.T, p *Pool) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		p.Close()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Close did not return in 3s — workers from an earlier size are still running, and every resize leaks another generation")
	}
}

func TestSubmittedJobsRun(t *testing.T) {
	p := New(2)
	var n int64
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		p.Submit(func() { atomic.AddInt64(&n, 1); wg.Done() })
	}
	wg.Wait()
	closeWithin(t, p)
	if atomic.LoadInt64(&n) != 20 {
		t.Errorf("ran %d jobs, want 20", atomic.LoadInt64(&n))
	}
}

func TestResizeReportsTheNewSize(t *testing.T) {
	p := New(4)
	p.Resize(1)
	if p.Size() != 1 {
		t.Errorf("Size = %d, want 1", p.Size())
	}
	closeWithin(t, p)
}

func TestJobsStillRunAfterResize(t *testing.T) {
	p := New(1)
	p.Resize(3)
	var n int64
	var wg sync.WaitGroup
	for i := 0; i < 30; i++ {
		wg.Add(1)
		p.Submit(func() { atomic.AddInt64(&n, 1); wg.Done() })
	}
	wg.Wait()
	closeWithin(t, p)
	if atomic.LoadInt64(&n) != 30 {
		t.Errorf("ran %d jobs, want 30", atomic.LoadInt64(&n))
	}
}

func TestGrownPoolRunsTheNewWorkerCountConcurrently(t *testing.T) {
	p := New(1)
	p.Resize(4)
	arrived := make(chan struct{}, 4)
	release := make(chan struct{})
	for i := 0; i < 4; i++ {
		p.Submit(func() {
			arrived <- struct{}{}
			<-release
		})
	}
	for i := 0; i < 4; i++ {
		select {
		case <-arrived:
		case <-time.After(3 * time.Second):
			t.Fatalf("only %d of 4 jobs were running at once — the new size must be applied", i)
		}
	}
	close(release)
	closeWithin(t, p)
}

func TestShrunkPoolHoldsTheNewConcurrencyCeiling(t *testing.T) {
	p := New(4)
	p.Resize(1)
	var live, peak int64
	var wg sync.WaitGroup
	for i := 0; i < 40; i++ {
		wg.Add(1)
		p.Submit(func() {
			defer wg.Done()
			n := atomic.AddInt64(&live, 1)
			for {
				old := atomic.LoadInt64(&peak)
				if n <= old || atomic.CompareAndSwapInt64(&peak, old, n) {
					break
				}
			}
			time.Sleep(time.Millisecond)
			atomic.AddInt64(&live, -1)
		})
	}
	wg.Wait()
	closeWithin(t, p)
	if got := atomic.LoadInt64(&peak); got > 1 {
		t.Errorf("peak concurrency was %d, want at most 1 — the retired workers must not keep running jobs", got)
	}
}

func TestEveryResizedGenerationIsRetired(t *testing.T) {
	p := New(4)
	p.Resize(2)
	p.Resize(3)
	closeWithin(t, p)
}
