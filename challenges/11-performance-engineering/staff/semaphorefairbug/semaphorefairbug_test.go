package semaphorefairbug

import (
	"sync"
	"testing"
)

func TestTryAcquireRespectsTheLimit(t *testing.T) {
	w := NewWeighted(4)
	if !w.TryAcquire(3) {
		t.Fatal("first TryAcquire(3) = false, want true")
	}
	if w.TryAcquire(3) {
		t.Errorf("second TryAcquire(3) = true, want false — 6 units would exceed the limit of 4")
	}
	if got := w.Held(); got != 3 {
		t.Errorf("Held = %d, want 3", got)
	}
}

func TestTryAcquireFitsExactly(t *testing.T) {
	w := NewWeighted(4)
	if !w.TryAcquire(1) || !w.TryAcquire(3) {
		t.Fatal("acquiring 1 then 3 within a limit of 4 must succeed")
	}
	if w.TryAcquire(1) {
		t.Errorf("TryAcquire beyond the limit = true, want false")
	}
}

func TestReleaseFreesCapacity(t *testing.T) {
	w := NewWeighted(4)
	w.TryAcquire(4)
	w.Release(4)
	if !w.TryAcquire(4) {
		t.Errorf("TryAcquire after full release = false, want true")
	}
}

func TestOversizedRequestIsRefused(t *testing.T) {
	w := NewWeighted(4)
	if w.TryAcquire(5) {
		t.Errorf("TryAcquire(5) on a limit of 4 = true, want false")
	}
}

func TestNeverExceedsTheLimitUnderConcurrency(t *testing.T) {
	const limit = 10
	w := NewWeighted(limit)
	var wg sync.WaitGroup
	var mu sync.Mutex
	peak := int64(0)
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				if w.TryAcquire(3) {
					mu.Lock()
					if h := w.Held(); h > peak {
						peak = h
					}
					mu.Unlock()
					w.Release(3)
				}
			}
		}()
	}
	wg.Wait()
	if peak > limit {
		t.Errorf("peak held = %d, want at most %d", peak, limit)
	}
}
