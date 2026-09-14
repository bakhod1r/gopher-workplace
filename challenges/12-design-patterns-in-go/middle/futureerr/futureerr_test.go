package futureerr

import (
	"errors"
	"sync"
	"testing"
	"time"
)

var errBoom = errors.New("boom")

func TestResolveThenGet(t *testing.T) {
	p, f := New[int]()

	if !p.Resolve(7, nil) {
		t.Error("first Resolve = false, want true")
	}
	v, err := f.Get()
	if v != 7 || err != nil {
		t.Errorf("Get = (%d, %v), want (7, nil)", v, err)
	}
}

func TestFutureCarriesError(t *testing.T) {
	p, f := New[int]()
	p.Resolve(0, errBoom)

	v, err := f.Get()
	if !errors.Is(err, errBoom) {
		t.Errorf("err = %v, want errBoom", err)
	}
	if v != 0 {
		t.Errorf("value = %d, want 0", v)
	}
}

func TestValueAndErrorTravelTogether(t *testing.T) {
	p, f := New[string]()
	p.Resolve("partial", errBoom)

	v, err := f.Get()
	if v != "partial" || !errors.Is(err, errBoom) {
		t.Errorf("Get = (%q, %v), want (\"partial\", errBoom)", v, err)
	}
}

func TestGetIsRepeatable(t *testing.T) {
	p, f := New[int]()
	p.Resolve(7, errBoom)

	for i := range 3 {
		v, err := f.Get()
		if v != 7 || !errors.Is(err, errBoom) {
			t.Fatalf("Get #%d = (%d, %v), want (7, errBoom)", i, v, err)
		}
	}
}

func TestSecondResolveIsIgnored(t *testing.T) {
	p, f := New[string]()

	if !p.Resolve("ok", nil) {
		t.Fatal("first Resolve = false, want true")
	}
	if p.Resolve("later", errBoom) {
		t.Error("second Resolve = true, want false")
	}

	v, err := f.Get()
	if v != "ok" || err != nil {
		t.Errorf("Get = (%q, %v), want (\"ok\", nil)", v, err)
	}
}

func TestGetBlocksUntilResolved(t *testing.T) {
	p, f := New[int]()

	got := make(chan int)
	go func() {
		v, _ := f.Get()
		got <- v
	}()

	select {
	case v := <-got:
		t.Fatalf("Get returned %d before Resolve", v)
	case <-time.After(20 * time.Millisecond):
	}

	p.Resolve(42, nil)

	select {
	case v := <-got:
		if v != 42 {
			t.Errorf("Get = %d, want 42", v)
		}
	case <-time.After(time.Second):
		t.Fatal("Get did not return after Resolve")
	}
}

func TestManyWaitersAllWake(t *testing.T) {
	p, f := New[int]()

	var wg sync.WaitGroup
	results := make([]int, 8)
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i], _ = f.Get()
		}()
	}

	p.Resolve(5, nil)
	wg.Wait()

	for i, v := range results {
		if v != 5 {
			t.Errorf("waiter %d got %d, want 5", i, v)
		}
	}
}

func TestDone(t *testing.T) {
	p, f := New[int]()

	if f.Done() {
		t.Error("Done = true before Resolve")
	}
	p.Resolve(1, nil)
	if !f.Done() {
		t.Error("Done = false after Resolve")
	}
}

func TestTryGetBeforeResolve(t *testing.T) {
	_, f := New[int]()

	v, err := f.TryGet()
	if !errors.Is(err, ErrNotReady) {
		t.Errorf("err = %v, want ErrNotReady", err)
	}
	if v != 0 {
		t.Errorf("value = %d, want the zero value", v)
	}
}

func TestTryGetAfterResolve(t *testing.T) {
	p, f := New[int]()
	p.Resolve(7, nil)

	v, err := f.TryGet()
	if v != 7 || err != nil {
		t.Errorf("TryGet = (%d, %v), want (7, nil)", v, err)
	}
}

func TestTryGetReportsTheResolvedError(t *testing.T) {
	p, f := New[int]()
	p.Resolve(0, errBoom)

	if _, err := f.TryGet(); !errors.Is(err, errBoom) {
		t.Errorf("err = %v, want errBoom (not ErrNotReady)", err)
	}
}

func TestGo(t *testing.T) {
	f := Go(func() (int, error) { return 7, nil })

	v, err := f.Get()
	if v != 7 || err != nil {
		t.Errorf("Get = (%d, %v), want (7, nil)", v, err)
	}
}

func TestGoPropagatesError(t *testing.T) {
	f := Go(func() (string, error) { return "", errBoom })

	if _, err := f.Get(); !errors.Is(err, errBoom) {
		t.Errorf("err = %v, want errBoom", err)
	}
}

func TestGoRunsConcurrently(t *testing.T) {
	release := make(chan struct{})
	f := Go(func() (int, error) {
		<-release
		return 1, nil
	})

	if f.Done() {
		t.Error("Done = true while fn is still running: Go must not run fn inline")
	}
	close(release)

	if v, _ := f.Get(); v != 1 {
		t.Errorf("Get = %d, want 1", v)
	}
}

func TestConcurrentResolveHasOneWinner(t *testing.T) {
	p, f := New[int]()

	var wg sync.WaitGroup
	wins := make([]bool, 4)
	for i := range wins {
		wg.Add(1)
		go func() {
			defer wg.Done()
			wins[i] = p.Resolve(i+1, nil)
		}()
	}
	wg.Wait()

	won := 0
	for _, w := range wins {
		if w {
			won++
		}
	}
	if won != 1 {
		t.Errorf("%d resolvers reported success, want exactly 1", won)
	}
	if v, _ := f.Get(); v < 1 || v > 4 {
		t.Errorf("Get = %d, want one of the resolved values", v)
	}
}
