package oncevalue

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

func TestGetComputesOnce(t *testing.T) {
	var calls atomic.Int64
	l := New(func() (string, error) {
		calls.Add(1)
		return "v", nil
	})
	for i := 0; i < 5; i++ {
		got, err := l.Get()
		if err != nil || got != "v" {
			t.Fatalf("Get = %q, %v, want v, nil", got, err)
		}
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("loader ran %d times, want 1", n)
	}
}

func TestGetCachesTheError(t *testing.T) {
	want := errors.New("boom")
	var calls atomic.Int64
	l := New(func() (string, error) {
		calls.Add(1)
		return "", want
	})
	for i := 0; i < 3; i++ {
		if _, err := l.Get(); !errors.Is(err, want) {
			t.Fatalf("err = %v, want %v", err, want)
		}
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("loader ran %d times, want 1: a failure must not be retried", n)
	}
}

func TestGetConcurrent(t *testing.T) {
	var calls atomic.Int64
	l := New(func() (string, error) {
		calls.Add(1)
		return "v", nil
	})
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				if got, _ := l.Get(); got != "v" {
					t.Errorf("Get = %q, want v", got)
					return
				}
			}
		}()
	}
	wg.Wait()
	if n := calls.Load(); n != 1 {
		t.Errorf("loader ran %d times, want 1", n)
	}
}

func TestGetWarmIsCheap(t *testing.T) {
	l := New(func() (string, error) { return "v", nil })
	l.Get()
	if n := testing.AllocsPerRun(500, func() { l.Get() }); n != 0 {
		t.Errorf("allocs = %v, want 0 on the warm path", n)
	}
}
