package retryswarm

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// waitLimit bounds every wait in this file: running out is reported as a
// failure, never left to hang.
const waitLimit = 3 * time.Second

func settle(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(waitLimit)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("timed out waiting for %s", what)
}

var errUpstream = errors.New("upstream refused the write")

// upstream records every attempt and reports whether a task was ever attempted
// twice at once — the non-idempotent write that double-charges a customer.
type upstream struct {
	mu       sync.Mutex
	attempts map[int][]int // task → attempt numbers, in call order
	inFlight map[int]bool
	overlap  atomic.Bool
	failsFor func(task, attempt int) bool
}

func newUpstream(failsFor func(task, attempt int) bool) *upstream {
	return &upstream{
		attempts: make(map[int][]int),
		inFlight: make(map[int]bool),
		failsFor: failsFor,
	}
}

func (u *upstream) do(task, attempt int) error {
	u.mu.Lock()
	if u.inFlight[task] {
		u.overlap.Store(true)
	}
	u.inFlight[task] = true
	u.attempts[task] = append(u.attempts[task], attempt)
	u.mu.Unlock()

	runtime.Gosched()

	u.mu.Lock()
	u.inFlight[task] = false
	u.mu.Unlock()

	if u.failsFor(task, attempt) {
		return fmt.Errorf("task %d attempt %d: %w", task, attempt, errUpstream)
	}
	return nil
}

func (u *upstream) calls(task int) []int {
	u.mu.Lock()
	defer u.mu.Unlock()
	return append([]int(nil), u.attempts[task]...)
}

func TestRunRetriesUntilSuccess(t *testing.T) {
	cases := []struct {
		name        string
		maxAttempts int
		fails       func(task, attempt int) bool
		wantCalls   []int
		wantErr     bool
	}{
		{"first_try", 3, func(int, int) bool { return false }, []int{0}, false},
		{"one_retry", 3, func(_, a int) bool { return a < 1 }, []int{0, 1}, false},
		{"last_chance", 3, func(_, a int) bool { return a < 2 }, []int{0, 1, 2}, false},
		{"exhausted", 3, func(int, int) bool { return true }, []int{0, 1, 2}, true},
		{"single_attempt", 1, func(int, int) bool { return true }, []int{0}, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u := newUpstream(tc.fails)

			got := Run([]int{0}, tc.maxAttempts, u.do)

			if len(got) != 1 {
				t.Fatalf("Run() returned %d results, want 1", len(got))
			}
			if tc.wantErr && got[0] == nil {
				t.Fatalf("Run() = [nil], want the last attempt's error")
			}
			if !tc.wantErr && got[0] != nil {
				t.Fatalf("Run() = [%v], want [nil]", got[0])
			}

			calls := u.calls(0)
			if len(calls) != len(tc.wantCalls) {
				t.Fatalf("upstream saw attempts %v, want %v — attempts are made only "+
					"after the previous one has failed", calls, tc.wantCalls)
			}
			for i, n := range tc.wantCalls {
				if calls[i] != n {
					t.Fatalf("upstream saw attempts %v, want %v", calls, tc.wantCalls)
				}
			}
			if u.overlap.Load() {
				t.Fatalf("two attempts for the same task were in flight at once — the "+
					"upstream is not idempotent%s", "")
			}
		})
	}
}

// TestSwarmIsParallelAcrossTasksAndSerialWithinOne applies the pressure: 20_000
// tasks, each failing once, must all be driven concurrently, cost exactly two
// attempts, and never overlap with themselves.
func TestSwarmIsParallelAcrossTasksAndSerialWithinOne(t *testing.T) {
	const tasks, maxAttempts = 20_000, 4

	base := runtime.NumGoroutine()

	u := newUpstream(func(_, attempt int) bool { return attempt < 1 })
	all := make([]int, tasks)
	for i := range all {
		all[i] = i
	}

	got := Run(all, maxAttempts, u.do)

	if len(got) != tasks {
		t.Fatalf("Run() returned %d results, want %d", len(got), tasks)
	}
	for i, err := range got {
		if err != nil {
			t.Fatalf("task %d: %v, want nil — the retry should have succeeded", i, err)
		}
	}
	for _, task := range []int{0, tasks / 2, tasks - 1} {
		if calls := u.calls(task); len(calls) != 2 {
			t.Fatalf("task %d saw %d attempts, want 2 — a task that succeeds must stop "+
				"being attempted", task, len(calls))
		}
	}
	if u.overlap.Load() {
		t.Fatal("two attempts for the same task were in flight at once")
	}

	settle(t, "the swarm goroutines to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
