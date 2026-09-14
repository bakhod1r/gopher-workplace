package singletondoublebug

import (
	"sync"
	"testing"
)

func TestGetIsStable(t *testing.T) {
	Reset()
	if a, b := Get(), Get(); a != b {
		t.Error("Get returned two different caches")
	}
	if Builds() != 1 {
		t.Errorf("Builds = %d, want 1", Builds())
	}
}

func TestSequentialGetBuildsOnce(t *testing.T) {
	Reset()
	for range 10 {
		_ = Get()
	}
	if Builds() != 1 {
		t.Errorf("Builds = %d, want 1", Builds())
	}
}

func TestStateIsShared(t *testing.T) {
	Reset()
	Get().Put("k", "v")
	if v, ok := Get().Get("k"); !ok || v != "v" {
		t.Errorf("Get(\"k\") = %q, %v, want \"v\", true", v, ok)
	}
}

// TestConcurrentGetBuildsOnce is the graded test: every goroutine must receive the
// same cache, and the constructor must run exactly once. Run under -race
// (make test does).
func TestConcurrentGetBuildsOnce(t *testing.T) {
	Reset()

	const workers = 64
	var wg sync.WaitGroup
	start := make(chan struct{})
	got := make([]*Cache, workers)

	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			got[i] = Get()
		}()
	}

	close(start)
	wg.Wait()

	for i, c := range got {
		if c != got[0] {
			t.Fatalf("goroutine %d received cache %d, goroutine 0 received cache %d",
				i, c.ID, got[0].ID)
		}
	}
	if n := Builds(); n != 1 {
		t.Errorf("Builds = %d, want 1: the cache was constructed more than once", n)
	}
}

func TestConcurrentWritesReachOneCache(t *testing.T) {
	Reset()

	const workers = 32
	var wg sync.WaitGroup
	start := make(chan struct{})

	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			Get().Put(string(rune('a'+i%26)), "v")
		}()
	}
	close(start)
	wg.Wait()

	if _, ok := Get().Get("a"); !ok {
		t.Error("a write is missing: it landed in a cache that was thrown away")
	}
	if n := Builds(); n != 1 {
		t.Errorf("Builds = %d, want 1", n)
	}
}

func TestResetRebuilds(t *testing.T) {
	Reset()
	first := Get()
	Reset()
	second := Get()
	if first == second {
		t.Error("Get returned the old cache after Reset")
	}
}
