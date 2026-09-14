package futurechainbug

import (
	"errors"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var errBoom = errors.New("boom")

func upper(s string) (string, error) { return strings.ToUpper(s), nil }

func TestChainAppliesFn(t *testing.T) {
	f := New()
	c := Then(f, upper)
	f.Resolve("ok", nil)

	v, err := c.Get()
	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if v != "OK" {
		t.Errorf("Get = %q, want OK", v)
	}
}

func TestChainWaitsForTheSource(t *testing.T) {
	f := New()
	c := Then(f, upper)

	got := make(chan string, 1)
	go func() {
		v, _ := c.Get()
		got <- v
	}()

	select {
	case v := <-got:
		t.Fatalf("Get returned %q before the source resolved", v)
	case <-time.After(20 * time.Millisecond):
	}

	f.Resolve("late", nil)

	select {
	case v := <-got:
		if v != "LATE" {
			t.Errorf("Get = %q, want LATE", v)
		}
	case <-time.After(time.Second):
		t.Fatal("Get did not wake after the source resolved")
	}
}

func TestSourceErrorShortCircuits(t *testing.T) {
	f := New()

	var calls atomic.Int64
	c := Then(f, func(s string) (string, error) {
		calls.Add(1)
		return s, nil
	})
	f.Resolve("ignored", errBoom)

	v, err := c.Get()
	if !errors.Is(err, errBoom) {
		t.Errorf("err = %v, want errBoom", err)
	}
	if v != "" {
		t.Errorf("value = %q, want empty", v)
	}
	if calls.Load() != 0 {
		t.Errorf("fn ran %d times, want 0 on a failed source", calls.Load())
	}
}

func TestFnErrorIsReported(t *testing.T) {
	f := New()
	c := Then(f, func(string) (string, error) { return "", errBoom })
	f.Resolve("ok", nil)

	if _, err := c.Get(); !errors.Is(err, errBoom) {
		t.Errorf("err = %v, want errBoom", err)
	}
}

func TestFnRunsOnceAcrossManyReads(t *testing.T) {
	f := New()

	var calls atomic.Int64
	c := Then(f, func(s string) (string, error) {
		calls.Add(1)
		return s + "!", nil
	})
	f.Resolve("ok", nil)

	for range 100 {
		if v, _ := c.Get(); v != "ok!" {
			t.Fatalf("Get = %q, want ok!", v)
		}
	}

	if got := calls.Load(); got != 1 {
		t.Errorf("fn ran %d times, want 1", got)
	}
}

func TestConcurrentReadersRunFnOnce(t *testing.T) {
	f := New()

	var calls atomic.Int64
	c := Then(f, func(s string) (string, error) {
		calls.Add(1)
		time.Sleep(10 * time.Millisecond)
		return s + "!", nil
	})

	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Get()
		}()
	}
	time.Sleep(20 * time.Millisecond)
	f.Resolve("ok", nil)
	wg.Wait()

	if got := calls.Load(); got != 1 {
		t.Errorf("fn ran %d times, want 1: one propagation, not one per reader", got)
	}
}

// The difficulty dial, part one: reading an already-resolved chain must be free.
func TestReadingAResolvedChainDoesNotAllocate(t *testing.T) {
	const ceiling = 0.0

	f := New()
	c := Then(f, upper)
	f.Resolve("ok", nil)
	c.Get() // resolve the chain

	got := testing.AllocsPerRun(2000, func() {
		c.Get()
	})

	if got > ceiling {
		t.Errorf("Get allocates %.1f objects per read, want at most %.1f: reading a chain must not start work",
			got, ceiling)
	}
}

// The difficulty dial, part two: readers of an unresolved chain must share one
// propagation. With one goroutine started per read, the goroutine count is twice
// what the readers themselves account for.
func TestReadsShareOnePropagation(t *testing.T) {
	const (
		readers = 300
		slack   = 30
	)

	f := New() // resolved only at the end of the test
	c := Then(f, upper)

	runtime.GC()
	before := runtime.NumGoroutine()

	var wg sync.WaitGroup
	for range readers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Get()
		}()
	}

	// Let every reader get as far as blocking on the chain.
	time.Sleep(300 * time.Millisecond)
	live := runtime.NumGoroutine()

	f.Resolve("ok", nil)
	wg.Wait()

	if extra := live - before - readers; extra > slack {
		t.Errorf("%d goroutines beyond the %d readers were alive (%d vs %d at rest), want at most %d: each read started its own propagation",
			extra, readers, live, before, slack)
	}
}

func TestGo(t *testing.T) {
	c := Then(Go(func() (string, error) { return "computed", nil }), upper)

	if v, _ := c.Get(); v != "COMPUTED" {
		t.Errorf("Get = %q, want COMPUTED", v)
	}
}
