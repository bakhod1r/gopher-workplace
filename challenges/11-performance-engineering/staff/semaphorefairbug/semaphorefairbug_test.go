package semaphorefairbug

import (
	"errors"
	"testing"
	"time"
)

var errTask = errors.New("task failed")

func ok() error   { return nil }
func fail() error { return errTask }

func TestSuccessfulTaskBalances(t *testing.T) {
	l := NewLimiter(2)
	if err := l.Do(ok); err != nil {
		t.Errorf("Do = %v, want nil", err)
	}
	if got := l.InFlight(); got != 0 {
		t.Errorf("InFlight = %d, want 0", got)
	}
}

func TestFailingTaskReturnsItsError(t *testing.T) {
	l := NewLimiter(2)
	if err := l.Do(fail); !errors.Is(err, errTask) {
		t.Errorf("Do = %v, want errTask", err)
	}
}

func TestFailingTaskBalancesToo(t *testing.T) {
	l := NewLimiter(2)
	for i := 0; i < 3; i++ {
		l.Do(fail)
	}
	if got := l.InFlight(); got != 0 {
		t.Errorf("InFlight after 3 failures = %d, want 0 — the failure path gave back more permits than it took", got)
	}
}

func TestRunAllCountsFailures(t *testing.T) {
	l := NewLimiter(2)
	tasks := []func() error{ok, fail, ok, fail, fail}
	if got := l.RunAll(tasks); got != 3 {
		t.Errorf("RunAll = %d failures, want 3", got)
	}
}

func TestPeakOfASerialRun(t *testing.T) {
	l := NewLimiter(4)
	l.Do(ok)
	l.Do(ok)
	if got := l.Peak(); got != 1 {
		t.Errorf("Peak of a serial run = %d, want 1", got)
	}
}

// Staff dial: with a mix of failing and succeeding tasks at scale, the
// observed peak concurrency must never exceed the configured limit.
func TestPeakNeverExceedsTheLimit(t *testing.T) {
	const limit = 4
	const n = 400

	l := NewLimiter(limit)
	tasks := make([]func() error, n)
	for i := range tasks {
		if i%3 == 0 {
			tasks[i] = func() error {
				time.Sleep(time.Millisecond)
				return errTask
			}
		} else {
			tasks[i] = func() error {
				time.Sleep(time.Millisecond)
				return nil
			}
		}
	}

	l.RunAll(tasks)

	if got := l.Peak(); got > limit {
		t.Errorf("Peak = %d, want at most %d — the failure path leaked permits, so the limit stopped holding", got, limit)
	}
	if got := l.InFlight(); got != 0 {
		t.Errorf("InFlight after the run = %d, want 0 — acquires and releases are not balanced", got)
	}
}
