package pipelinegate

import (
	"runtime"
	"sort"
	"testing"
	"time"
)

// await spins until cond holds, failing the test instead of hanging forever.
func await(t *testing.T, cond func() bool, what string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("timed out waiting for %s", what)
}

func collect(t *testing.T, ch <-chan int, n int) []int {
	t.Helper()
	out := make([]int, 0, n)
	for i := 0; i < n; i++ {
		select {
		case v := <-ch:
			out = append(out, v)
		case <-time.After(3 * time.Second):
			t.Fatalf("only %d of %d workers were admitted", len(out), n)
		}
	}
	sort.Ints(out)
	return out
}

func TestAcquireWithCredits(t *testing.T) {
	cases := []struct {
		name    string
		grant   int
		takes   int
		wantSeq []int
	}{
		{"single_credit", 1, 1, []int{0}},
		{"two_credits", 2, 2, []int{0, 1}},
		{"partial_use", 3, 2, []int{1, 2}},
		{"grant_in_bursts", 4, 4, []int{0, 1, 2, 3}},
		{"one_of_many", 5, 1, []int{4}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := NewGate()
			g.Grant(tc.grant)
			got := make([]int, 0, tc.takes)
			for i := 0; i < tc.takes; i++ {
				got = append(got, g.Acquire())
			}
			sort.Ints(got)
			if len(got) != len(tc.wantSeq) {
				t.Fatalf("got %v, want %v", got, tc.wantSeq)
			}
			for i := range got {
				if got[i] != tc.wantSeq[i] {
					t.Fatalf("got %v, want %v", got, tc.wantSeq)
				}
			}
			if c := g.Credits(); c != tc.grant-tc.takes {
				t.Errorf("Credits() = %d, want %d", c, tc.grant-tc.takes)
			}
		})
	}
}

// TestResumeDoesNotAdmitWithoutCredits is the regression test. Resume changes
// the pause flag and broadcasts, but grants nothing: a worker woken by it must
// re-check the predicate and go back to sleep rather than spend a credit that
// does not exist.
func TestResumeDoesNotAdmitWithoutCredits(t *testing.T) {
	const workers = 3
	g := NewGate()
	admitted := make(chan int, workers)
	for i := 0; i < workers; i++ {
		go func() { admitted <- g.Acquire() }()
	}
	await(t, func() bool { return g.Waiting() == workers }, "all workers to park in Acquire")

	g.Pause()
	g.Resume()

	// A broadcast that grants nothing must leave every worker parked. Give the
	// woken goroutines a bounded window to misbehave before granting credits.
	deadline := time.Now().Add(300 * time.Millisecond)
	for time.Now().Before(deadline) {
		if c := g.Credits(); c < 0 {
			t.Fatalf("Credits() = %d after Resume: a worker was admitted without a credit", c)
		}
		if g.Waiting() != workers {
			t.Fatalf("Waiting() = %d after Resume, want %d: a worker left the gate without a credit",
				g.Waiting(), workers)
		}
		runtime.Gosched()
	}

	g.Grant(workers)

	got := collect(t, admitted, workers)
	for _, left := range got {
		if left < 0 {
			t.Fatalf("a worker was admitted against a credit that did not exist: remaining credits %v", got)
		}
	}
	want := []int{0, 1, 2}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("remaining credits per admission = %v, want %v", got, want)
		}
	}
	if c := g.Credits(); c != 0 {
		t.Errorf("Credits() = %d, want 0", c)
	}
}

// TestPauseHoldsWorkers checks that a paused gate admits nobody even with
// credits available, and releases everyone once resumed.
func TestPauseHoldsWorkers(t *testing.T) {
	const workers = 4
	g := NewGate()
	g.Pause()
	g.Grant(workers)

	admitted := make(chan int, workers)
	for i := 0; i < workers; i++ {
		go func() { admitted <- g.Acquire() }()
	}
	await(t, func() bool { return g.Waiting() == workers }, "all workers to park while paused")

	if c := g.Credits(); c != workers {
		t.Fatalf("Credits() = %d while paused, want %d — a worker got through", c, workers)
	}

	g.Resume()
	collect(t, admitted, workers)
	if c := g.Credits(); c != 0 {
		t.Errorf("Credits() = %d, want 0", c)
	}
}
