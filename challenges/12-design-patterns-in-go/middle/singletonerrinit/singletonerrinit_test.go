package singletonerrinit

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

func reset(t *testing.T) {
	t.Helper()
	Reset()
	SetDSN("")
	attempts = 0
}

func TestFailedInitReturnsTheError(t *testing.T) {
	reset(t)

	p, err := Get()
	if !errors.Is(err, ErrNoDSN) {
		t.Fatalf("error = %v, want ErrNoDSN", err)
	}
	if p != nil {
		t.Errorf("pool = %v, want nil on failure", p)
	}
	if Attempts() != 1 {
		t.Errorf("Attempts = %d, want 1", Attempts())
	}
}

func TestRetryAfterFailure(t *testing.T) {
	reset(t)

	if _, err := Get(); err == nil {
		t.Fatal("first Get succeeded, want ErrNoDSN")
	}

	SetDSN("postgres://x")
	p, err := Get()
	if err != nil {
		t.Fatalf("second Get error = %v, want nil", err)
	}
	if p == nil || p.DSN != "postgres://x" {
		t.Fatalf("pool = %v, want one built from the new DSN", p)
	}
	if Attempts() != 2 {
		t.Errorf("Attempts = %d, want 2", Attempts())
	}
}

func TestSuccessIsFinal(t *testing.T) {
	reset(t)
	SetDSN("postgres://x")

	first, err := Get()
	if err != nil {
		t.Fatalf("Get error = %v", err)
	}

	SetDSN("postgres://changed")
	second, err := Get()
	if err != nil {
		t.Fatalf("Get error = %v", err)
	}

	if first != second {
		t.Error("Get returned a different pool after a successful initialisation")
	}
	if Attempts() != 1 {
		t.Errorf("Attempts = %d, want 1: the opener must not run again", Attempts())
	}
}

func TestResetForcesReopen(t *testing.T) {
	reset(t)
	SetDSN("postgres://x")

	first, _ := Get()
	Reset()
	second, err := Get()
	if err != nil {
		t.Fatalf("Get after Reset error = %v", err)
	}
	if first == second {
		t.Error("Get returned the old pool after Reset")
	}
	if Attempts() != 2 {
		t.Errorf("Attempts = %d, want 2", Attempts())
	}
}

func TestManyFailuresThenSuccess(t *testing.T) {
	reset(t)

	for range 3 {
		if _, err := Get(); !errors.Is(err, ErrNoDSN) {
			t.Fatalf("error = %v, want ErrNoDSN", err)
		}
	}
	if Attempts() != 3 {
		t.Errorf("Attempts = %d, want 3: every failure retries", Attempts())
	}

	SetDSN("postgres://x")
	if _, err := Get(); err != nil {
		t.Fatalf("error = %v, want nil", err)
	}
	if Attempts() != 4 {
		t.Errorf("Attempts = %d, want 4", Attempts())
	}
}

func TestConcurrentGetOpensOnce(t *testing.T) {
	reset(t)
	SetDSN("postgres://x")

	const workers = 32
	var wg sync.WaitGroup
	var failures atomic.Int32
	pools := make([]*Pool, workers)

	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p, err := Get()
			if err != nil {
				failures.Add(1)
				return
			}
			pools[i] = p
		}()
	}
	wg.Wait()

	if failures.Load() != 0 {
		t.Fatalf("%d goroutines failed", failures.Load())
	}
	for i, p := range pools {
		if p != pools[0] {
			t.Fatalf("goroutine %d got a different pool", i)
		}
	}
	if Attempts() != 1 {
		t.Errorf("Attempts = %d, want 1", Attempts())
	}
}
