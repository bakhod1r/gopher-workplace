package singletonconfig

import (
	"sync"
	"testing"
)

func TestGetReturnsAConfig(t *testing.T) {
	c := Get()
	if c == nil {
		t.Fatal("Get() = nil")
	}
	if c.Env != "production" || c.MaxConns != 100 {
		t.Errorf("config = %+v, want production/100", *c)
	}
}

func TestGetReturnsTheSameInstance(t *testing.T) {
	if a, b := Get(), Get(); a != b {
		t.Error("Get() returned two different pointers")
	}
}

func TestLoaderRunsOnce(t *testing.T) {
	for range 5 {
		_ = Get()
	}
	if got := Loads(); got != 1 {
		t.Errorf("Loads() = %d, want 1", got)
	}
}

func TestEnvUsesTheSingleton(t *testing.T) {
	if got := Env(); got != "production" {
		t.Errorf("Env() = %q, want \"production\"", got)
	}
	if got := Loads(); got != 1 {
		t.Errorf("Loads() = %d, want 1: Env must not build a second config", got)
	}
}

func TestConcurrentGet(t *testing.T) {
	const workers = 32

	var wg sync.WaitGroup
	got := make([]*Config, workers)

	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i] = Get()
		}()
	}
	wg.Wait()

	for i, c := range got {
		if c != got[0] {
			t.Fatalf("goroutine %d got a different instance", i)
		}
	}
	if n := Loads(); n != 1 {
		t.Errorf("Loads() = %d, want 1 after concurrent access", n)
	}
}

func TestMutationIsVisibleEverywhere(t *testing.T) {
	Get().MaxConns = 250
	defer func() { Get().MaxConns = 100 }()

	if got := Get().MaxConns; got != 250 {
		t.Errorf("MaxConns = %d, want 250: every caller shares one config", got)
	}
}
