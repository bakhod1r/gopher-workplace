package poolresults

import (
	"runtime"
	"sort"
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

// collect drains the results under a hard bound, so a pool that never hands the
// channel back — or never closes it — fails instead of hanging.
func collect(t *testing.T, workers int, jobs []int, do func(int) int) []int {
	t.Helper()
	done := make(chan []int, 1)
	go func() {
		out := Run(workers, jobs, do)
		var got []int
		for v := range out {
			got = append(got, v)
		}
		done <- got
	}()
	select {
	case got := <-done:
		return got
	case <-time.After(waitLimit):
		t.Fatal("the batch never completed — Run must hand the results channel back " +
			"before the work is done, and close it after")
		return nil
	}
}

func TestRunProcessesEveryJob(t *testing.T) {
	cases := []struct {
		workers int
		jobs    []int
	}{
		{1, nil},
		{1, []int{1}},
		{4, []int{1, 2, 3}},
		{3, []int{5, 6, 7, 8, 9, 10}},
	}

	for _, tc := range cases {
		got := collect(t, tc.workers, tc.jobs, func(j int) int { return j * 2 })

		if len(got) != len(tc.jobs) {
			t.Fatalf("workers=%d jobs=%v: got %d results, want %d",
				tc.workers, tc.jobs, len(got), len(tc.jobs))
		}
		want := make([]int, len(tc.jobs))
		for i, j := range tc.jobs {
			want[i] = j * 2
		}
		sort.Ints(got)
		sort.Ints(want)
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("workers=%d: results %v, want %v", tc.workers, got, want)
			}
		}
	}
}

// TestResultsStreamBeforeTheBatchEnds is the discriminator: the consumer starts
// reading while the workers are still going, which is the whole point of
// returning a channel.
func TestResultsStreamBeforeTheBatchEnds(t *testing.T) {
	const jobs = 200

	all := make([]int, jobs)
	for i := range all {
		all[i] = i
	}

	out := Run(4, all, func(j int) int { return j })

	select {
	case _, ok := <-out:
		if !ok {
			t.Fatal("the results channel was closed before any result arrived")
		}
	case <-time.After(waitLimit):
		t.Fatal("no result arrived — Run did not return until the batch was finished")
	}

	for range out {
	}
}

// TestWideBatchCompletesAndLeavesNothingRunning applies the pressure.
func TestWideBatchCompletesAndLeavesNothingRunning(t *testing.T) {
	const workers, jobs = 16, 100_000

	base := runtime.NumGoroutine()

	all := make([]int, jobs)
	for i := range all {
		all[i] = i
	}

	got := collect(t, workers, all, func(j int) int { return j + 1 })

	if len(got) != jobs {
		t.Fatalf("got %d results, want %d", len(got), jobs)
	}
	sum := 0
	for _, v := range got {
		sum += v
	}
	if want := jobs * (jobs + 1) / 2; sum != want {
		t.Fatalf("results sum to %d, want %d", sum, want)
	}

	settle(t, "the pool to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
