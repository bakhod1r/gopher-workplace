package poolworker

import "testing"

func TestWorkerDo(t *testing.T) {
	w := &Worker{ID: 2}
	if got := w.Do("index"); got != "w2:index" {
		t.Errorf("Do(\"index\") = %q, want %q", got, "w2:index")
	}
	if got := w.Do("flush"); got != "w2:flush" {
		t.Errorf("Do(\"flush\") = %q, want %q", got, "w2:flush")
	}
	if w.Jobs != 2 {
		t.Errorf("Jobs = %d after two calls, want 2", w.Jobs)
	}
}

func TestNewWorkerPool(t *testing.T) {
	p := NewWorkerPool(3)
	if p.Size() != 3 {
		t.Errorf("Size() = %d, want 3", p.Size())
	}
	if p.Available() != 3 {
		t.Errorf("Available() = %d, want 3: every worker starts free", p.Available())
	}
}

func TestNewWorkerPoolEmpty(t *testing.T) {
	for _, n := range []int{0, -1, -7} {
		p := NewWorkerPool(n)
		if p.Size() != 0 || p.Available() != 0 {
			t.Errorf("NewWorkerPool(%d): Size = %d, Available = %d, want 0, 0", n, p.Size(), p.Available())
		}
		if w, ok := p.Acquire(); ok || w != nil {
			t.Errorf("NewWorkerPool(%d).Acquire() = %v, %v, want nil, false", n, w, ok)
		}
	}
}

func TestAcquireHandsOutDistinctWorkers(t *testing.T) {
	p := NewWorkerPool(3)

	seen := map[int]bool{}
	for i := range 3 {
		w, ok := p.Acquire()
		if !ok {
			t.Fatalf("Acquire #%d failed, want a worker (Available was %d)", i+1, p.Available())
		}
		if seen[w.ID] {
			t.Fatalf("Acquire #%d handed out worker %d again while it was still lent out", i+1, w.ID)
		}
		seen[w.ID] = true
	}
	if p.Available() != 0 {
		t.Errorf("Available() = %d after acquiring all 3, want 0", p.Available())
	}
	if w, ok := p.Acquire(); ok {
		t.Errorf("Acquire() on an exhausted pool = %v, true, want nil, false: the pool must not grow", w)
	}
	if p.Size() != 3 {
		t.Errorf("Size() = %d, want 3: Size counts owned workers, not free ones", p.Size())
	}
}

func TestWorkerIDsAreOneToN(t *testing.T) {
	p := NewWorkerPool(4)
	seen := map[int]bool{}
	for range 4 {
		w, _ := p.Acquire()
		seen[w.ID] = true
	}
	for id := 1; id <= 4; id++ {
		if !seen[id] {
			t.Errorf("no worker with ID %d, want IDs 1..4, got %v", id, seen)
		}
	}
}

func TestReleaseMakesAWorkerAvailableAgain(t *testing.T) {
	p := NewWorkerPool(2)

	a, _ := p.Acquire()
	b, _ := p.Acquire()
	if p.Available() != 0 {
		t.Fatalf("Available() = %d, want 0", p.Available())
	}

	p.Release(a)
	if p.Available() != 1 {
		t.Errorf("Available() = %d after one Release, want 1", p.Available())
	}
	p.Release(b)
	if p.Available() != 2 {
		t.Errorf("Available() = %d after two Releases, want 2", p.Available())
	}
}

func TestAcquireIsLastInFirstOut(t *testing.T) {
	p := NewWorkerPool(3)

	a, _ := p.Acquire()
	b, _ := p.Acquire()
	p.Release(a)
	p.Release(b)

	got, _ := p.Acquire()
	if got != b {
		t.Errorf("Acquire() returned worker %d, want %d: the pool hands back the most recently released worker", got.ID, b.ID)
	}
}

func TestReleaseIgnoresNil(t *testing.T) {
	p := NewWorkerPool(2)
	p.Release(nil)
	if p.Available() != 2 {
		t.Fatalf("Available() = %d after Release(nil), want 2", p.Available())
	}
	for range 2 {
		if w, ok := p.Acquire(); !ok || w == nil {
			t.Fatalf("Acquire() = %v, %v, want a real worker: a nil release must never be pooled", w, ok)
		}
	}
}

func TestReleaseBeyondCapacityIsIgnored(t *testing.T) {
	p := NewWorkerPool(2)

	w, _ := p.Acquire()
	p.Release(w)
	p.Release(w)
	p.Release(w)

	if p.Available() != 2 {
		t.Errorf("Available() = %d after repeated Release, want 2: the pool never holds more than Size workers", p.Available())
	}
}

func TestWorkerStateSurvivesReuse(t *testing.T) {
	p := NewWorkerPool(1)

	w, _ := p.Acquire()
	w.Do("a")
	p.Release(w)

	again, _ := p.Acquire()
	again.Do("b")
	if again.Jobs != 2 {
		t.Errorf("Jobs = %d, want 2: Acquire reuses the worker rather than building a new one", again.Jobs)
	}
}
