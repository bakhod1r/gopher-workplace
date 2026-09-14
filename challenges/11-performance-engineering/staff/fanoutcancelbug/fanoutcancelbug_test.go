package fanoutcancelbug

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestFanOutResultsInInputOrder(t *testing.T) {
	got, err := FanOut(context.Background(), []int{1, 2, 3, 4}, 3, func(v int) int { return v * 2 })
	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	want := []int{2, 4, 6, 8}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("FanOut = %v, want %v", got, want)
		}
	}
}

func TestFanOutSingleItem(t *testing.T) {
	got, err := FanOut(context.Background(), []int{7}, 4, func(v int) int { return v + 1 })
	if err != nil || len(got) != 1 || got[0] != 8 {
		t.Errorf("FanOut = %v, %v, want [8], nil", got, err)
	}
}

func TestFanOutEmptyInput(t *testing.T) {
	got, err := FanOut(context.Background(), nil, 4, func(v int) int { return v })
	if err != nil || len(got) != 0 {
		t.Errorf("FanOut = %v, %v, want [], nil", got, err)
	}
}

func TestFanOutReturnsCancellationError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got, err := FanOut(ctx, []int{1, 2, 3}, 2, func(v int) int { return v })
	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
	if got != nil {
		t.Errorf("result = %v, want nil on cancellation", got)
	}
}

func TestFanOutStopsWorkingWhenCancelled(t *testing.T) {
	const items = 100000
	const cancelAfter = 50

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	in := make([]int, items)
	var calls atomic.Int64
	f := func(v int) int {
		if calls.Add(1) == cancelAfter {
			cancel()
		}
		return v
	}

	done := make(chan error, 1)
	go func() {
		_, err := FanOut(ctx, in, 4, f)
		done <- err
	}()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v, want context.Canceled", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("FanOut did not return within 3s of cancellation — its workers must stop taking work")
	}

	if n := calls.Load(); n > cancelAfter+1000 {
		t.Errorf("f was called %d times, want at most %d — the workers kept going after the caller gave up", n, cancelAfter+1000)
	}
}

func TestFanOutWithSlowWorkShutsDownPromptly(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	const items = 20000
	in := make([]int, items)
	var calls atomic.Int64
	f := func(v int) int {
		if calls.Add(1) == 5 {
			cancel()
		}
		time.Sleep(time.Millisecond)
		return v
	}

	done := make(chan struct{})
	go func() {
		_, _ = FanOut(ctx, in, 8, f)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatalf("FanOut did not return within 3s of cancellation, with %d of %d items processed — a cancelled fan-out must not outlive its caller", calls.Load(), items)
	}
}
