package futurectxbug

import (
	"context"
	"errors"
	"runtime"
	"sync"
	"testing"
	"time"
)

var errBoom = errors.New("boom")

// getWithin runs Get in a goroutine and fails if it has not returned in time.
func getWithin(t *testing.T, f *Future, ctx context.Context, d time.Duration) (string, error) {
	t.Helper()

	type result struct {
		val string
		err error
	}
	ch := make(chan result, 1)
	go func() {
		v, err := f.Get(ctx)
		ch <- result{v, err}
	}()

	select {
	case r := <-ch:
		return r.val, r.err
	case <-time.After(d):
		t.Fatal("Get did not return: it is ignoring the context")
		return "", nil
	}
}

func TestGetResolved(t *testing.T) {
	f := New()
	f.Resolve("ok", nil)

	v, err := getWithin(t, f, context.Background(), time.Second)
	if v != "ok" || err != nil {
		t.Errorf("Get = (%q, %v), want (\"ok\", nil)", v, err)
	}
}

func TestGetCarriesTheError(t *testing.T) {
	f := New()
	f.Resolve("partial", errBoom)

	v, err := getWithin(t, f, context.Background(), time.Second)
	if v != "partial" || !errors.Is(err, errBoom) {
		t.Errorf("Get = (%q, %v), want (\"partial\", errBoom)", v, err)
	}
}

func TestGetIsRepeatable(t *testing.T) {
	f := New()
	f.Resolve("ok", nil)

	for i := range 3 {
		if v, _ := getWithin(t, f, context.Background(), time.Second); v != "ok" {
			t.Fatalf("Get #%d = %q, want ok", i, v)
		}
	}
}

func TestGetWaitsForResolution(t *testing.T) {
	f := New()

	got := make(chan string, 1)
	go func() {
		v, _ := f.Get(context.Background())
		got <- v
	}()

	select {
	case v := <-got:
		t.Fatalf("Get returned %q before Resolve", v)
	case <-time.After(20 * time.Millisecond):
	}

	f.Resolve("late", nil)

	select {
	case v := <-got:
		if v != "late" {
			t.Errorf("Get = %q, want late", v)
		}
	case <-time.After(time.Second):
		t.Fatal("Get did not wake after Resolve")
	}
}

func TestGetWithCancelledContext(t *testing.T) {
	f := New()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	v, err := getWithin(t, f, ctx, time.Second)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
	if v != "" {
		t.Errorf("value = %q, want empty", v)
	}
}

func TestGetRespectsADeadline(t *testing.T) {
	f := New()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err := getWithin(t, f, ctx, 2*time.Second)
	elapsed := time.Since(start)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want context.DeadlineExceeded", err)
	}
	if elapsed > time.Second {
		t.Errorf("Get returned after %v, want about the deadline", elapsed)
	}
}

func TestCancellingOneWaiterDoesNotDisturbTheOthers(t *testing.T) {
	f := New()

	ctx, cancel := context.WithCancel(context.Background())
	go func() { f.Get(ctx) }()
	cancel()

	patient := make(chan string, 1)
	go func() {
		v, _ := f.Get(context.Background())
		patient <- v
	}()

	time.Sleep(20 * time.Millisecond)
	f.Resolve("value", nil)

	select {
	case v := <-patient:
		if v != "value" {
			t.Errorf("patient waiter got %q, want value", v)
		}
	case <-time.After(time.Second):
		t.Fatal("the patient waiter never woke")
	}
}

func TestResolutionWinsOverALiveContext(t *testing.T) {
	f := New()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	f.Resolve("ok", nil)

	v, err := getWithin(t, f, ctx, time.Second)
	if v != "ok" || err != nil {
		t.Errorf("Get = (%q, %v), want (\"ok\", nil)", v, err)
	}
}

// The difficulty dial: waiters that give up must actually go away. A Get that
// ignores its context parks its goroutine — and everything that goroutine
// references — until a resolution that may never come.
func TestAbandonedWaitersDoNotLeak(t *testing.T) {
	const (
		waiters = 200
		slack   = 25 // goroutines the runtime may have in flight anyway
	)

	// A future nobody will ever resolve — a request whose upstream vanished.
	f := New()

	runtime.GC()
	before := runtime.NumGoroutine()

	var wg sync.WaitGroup
	for range waiters {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
			defer cancel()
			f.Get(ctx)
		}()
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("abandoned waiters never returned: Get ignores its context")
	}

	// Give the scheduler a moment to retire the goroutines.
	for range 20 {
		if runtime.NumGoroutine() <= before+slack {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}

	if after := runtime.NumGoroutine(); after > before+slack {
		t.Errorf("%d goroutines remain after %d abandoned waits (was %d): every waiter that gave up is still parked",
			after, waiters, before)
	}
}

func TestFirstResolvesFromTheFastest(t *testing.T) {
	slow := New()
	fast := New()
	fast.Resolve("fast", nil)

	out := First(context.Background(), slow, fast)

	select {
	case <-out.Wait():
	case <-time.After(time.Second):
		t.Fatal("First never resolved")
	}
	if v, _ := getWithin(t, out, context.Background(), time.Second); v != "fast" {
		t.Errorf("First = %q, want fast", v)
	}
}

func TestGo(t *testing.T) {
	f := Go(func() (string, error) { return "computed", nil })

	if v, _ := getWithin(t, f, context.Background(), time.Second); v != "computed" {
		t.Errorf("Get = %q, want computed", v)
	}
}
