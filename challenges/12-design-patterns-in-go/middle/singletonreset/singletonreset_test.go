package singletonreset

import (
	"sync"
	"testing"
)

func TestGetIsStable(t *testing.T) {
	Reset()
	if a, b := Get(), Get(); a != b {
		t.Error("Get returned two different registries")
	}
}

func TestDefaultsAreSeeded(t *testing.T) {
	Reset()
	r := Get()
	if r.Len() != 2 {
		t.Errorf("Len = %d, want 2", r.Len())
	}
	if r.Enabled("beta") {
		t.Error("beta = true, want false by default")
	}
	if r.Enabled("nosuchflag") {
		t.Error("unknown flag reported enabled")
	}
}

func TestStateIsShared(t *testing.T) {
	Reset()
	Get().Set("beta", true)
	if !Get().Enabled("beta") {
		t.Error("a write through one Get is not visible through another")
	}
}

func TestResetBuildsAFreshRegistry(t *testing.T) {
	Reset()
	first := Get()
	first.Set("beta", true)

	Reset()
	second := Get()

	if first == second {
		t.Fatal("Get returned the old registry after Reset")
	}
	if second.Enabled("beta") {
		t.Error("the new registry inherited state from the old one")
	}
}

func TestBuildsOncePerLifetime(t *testing.T) {
	Reset()
	builds = 0

	for range 5 {
		_ = Get()
	}
	if Builds() != 1 {
		t.Errorf("Builds = %d, want 1", Builds())
	}

	Reset()
	_ = Get()
	if Builds() != 2 {
		t.Errorf("Builds = %d, want 2 after Reset", Builds())
	}
}

func TestResetBeforeAnyGet(t *testing.T) {
	Reset()
	Reset() // must not panic
	if Get() == nil {
		t.Error("Get after a double Reset = nil")
	}
}

func TestHeldRegistryKeepsWorking(t *testing.T) {
	Reset()
	held := Get()
	held.Set("beta", true)

	Reset()

	if !held.Enabled("beta") {
		t.Error("a registry held across a Reset stopped working")
	}
	if Get().Enabled("beta") {
		t.Error("the new registry sees the old one's state")
	}
}

func TestConcurrentGetBuildsOnce(t *testing.T) {
	Reset()
	builds = 0

	const workers = 32
	var wg sync.WaitGroup
	got := make([]*Registry, workers)

	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i] = Get()
		}()
	}
	wg.Wait()

	for i, r := range got {
		if r != got[0] {
			t.Fatalf("goroutine %d got a different registry", i)
		}
	}
	if Builds() != 1 {
		t.Errorf("Builds = %d, want 1", Builds())
	}
}

func TestConcurrentGetAndReset(t *testing.T) {
	Reset()

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 200 {
				if Get() == nil {
					t.Error("Get returned nil")
					return
				}
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for range 50 {
			Reset()
		}
	}()
	wg.Wait()
}
