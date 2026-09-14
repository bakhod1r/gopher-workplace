package futureall

import (
	"errors"
	"slices"
	"sync"
	"testing"
	"time"
)

var (
	errA = errors.New("a failed")
	errB = errors.New("b failed")
)

func ok(v int) *Future {
	return Start(func() (int, error) { return v, nil })
}

func fail(err error) *Future {
	return Start(func() (int, error) { return 0, err })
}

func TestWaitNoFutures(t *testing.T) {
	got, err := Wait()
	if err != nil {
		t.Errorf("err = %v, want nil", err)
	}
	if len(got) != 0 {
		t.Errorf("values = %v, want empty", got)
	}
}

func TestWaitAllSucceed(t *testing.T) {
	got, err := Wait(ok(1), ok(2), ok(3))
	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if !slices.Equal(got, []int{1, 2, 3}) {
		t.Errorf("values = %v, want [1 2 3]", got)
	}
}

func TestWaitKeepsArgumentOrder(t *testing.T) {
	slow := Start(func() (int, error) {
		time.Sleep(30 * time.Millisecond)
		return 1, nil
	})
	fast := ok(2)

	got, err := Wait(slow, fast)
	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if !slices.Equal(got, []int{1, 2}) {
		t.Errorf("values = %v, want [1 2]: order is argument order, not completion order", got)
	}
}

func TestWaitReturnsFirstErrorByPosition(t *testing.T) {
	slowFail := Start(func() (int, error) {
		time.Sleep(30 * time.Millisecond)
		return 0, errA
	})
	fastFail := fail(errB)

	_, err := Wait(ok(1), slowFail, fastFail)
	if !errors.Is(err, errA) {
		t.Errorf("err = %v, want errA: the earliest failing position wins, not the earliest to finish", err)
	}
}

func TestWaitNilValuesOnError(t *testing.T) {
	got, err := Wait(ok(1), fail(errA))
	if !errors.Is(err, errA) {
		t.Fatalf("err = %v, want errA", err)
	}
	if got != nil {
		t.Errorf("values = %v, want nil on error", got)
	}
}

func TestWaitWaitsForEveryFuture(t *testing.T) {
	var mu sync.Mutex
	finished := 0
	mark := func(d time.Duration, err error) *Future {
		return Start(func() (int, error) {
			time.Sleep(d)
			mu.Lock()
			finished++
			mu.Unlock()
			return 0, err
		})
	}

	_, err := Wait(mark(0, errA), mark(30*time.Millisecond, nil), mark(40*time.Millisecond, nil))
	if !errors.Is(err, errA) {
		t.Fatalf("err = %v, want errA", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if finished != 3 {
		t.Errorf("finished = %d, want 3: Wait must not return before every future resolves", finished)
	}
}

func TestWaitIsRepeatable(t *testing.T) {
	fs := []*Future{ok(1), ok(2)}

	first, _ := Wait(fs...)
	second, _ := Wait(fs...)

	if !slices.Equal(first, second) {
		t.Errorf("second Wait = %v, want %v: futures are readable more than once", second, first)
	}
}

func TestWaitAnyReturnsTheFirstToResolve(t *testing.T) {
	slow := Start(func() (int, error) {
		time.Sleep(50 * time.Millisecond)
		return 1, nil
	})
	fast := ok(2)

	idx, val, err := WaitAny(slow, fast)
	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if idx != 1 || val != 2 {
		t.Errorf("WaitAny = (%d, %d), want (1, 2)", idx, val)
	}
}

func TestWaitAnyReportsAnError(t *testing.T) {
	idx, _, err := WaitAny(fail(errA))
	if idx != 0 {
		t.Errorf("index = %d, want 0", idx)
	}
	if !errors.Is(err, errA) {
		t.Errorf("err = %v, want errA", err)
	}
}

func TestWaitAnyNoFutures(t *testing.T) {
	idx, val, err := WaitAny()
	if idx != -1 || val != 0 || err != nil {
		t.Errorf("WaitAny() = (%d, %d, %v), want (-1, 0, nil)", idx, val, err)
	}
}

func TestWaitAnyDoesNotWaitForTheRest(t *testing.T) {
	block := make(chan struct{})
	defer close(block)

	blocked := Start(func() (int, error) {
		<-block
		return 9, nil
	})

	done := make(chan struct{})
	go func() {
		WaitAny(blocked, ok(2))
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("WaitAny blocked on an unresolved future")
	}
}

func TestCollectRunsConcurrently(t *testing.T) {
	release := make(chan struct{})
	var started sync.WaitGroup
	started.Add(2)

	go func() {
		started.Wait()
		close(release)
	}()

	// Each fn blocks until both have started, so a serial Collect deadlocks.
	fn := func(v int) func() (int, error) {
		return func() (int, error) {
			started.Done()
			<-release
			return v, nil
		}
	}

	got, err := Collect(fn(1), fn(2))
	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if !slices.Equal(got, []int{1, 2}) {
		t.Errorf("values = %v, want [1 2]", got)
	}
}

func TestCollectReportsTheFirstError(t *testing.T) {
	_, err := Collect(
		func() (int, error) { return 1, nil },
		func() (int, error) { return 0, errA },
		func() (int, error) { return 0, errB },
	)
	if !errors.Is(err, errA) {
		t.Errorf("err = %v, want errA", err)
	}
}

func TestCollectNoFuncs(t *testing.T) {
	got, err := Collect()
	if err != nil || len(got) != 0 {
		t.Errorf("Collect() = (%v, %v), want (empty, nil)", got, err)
	}
}
