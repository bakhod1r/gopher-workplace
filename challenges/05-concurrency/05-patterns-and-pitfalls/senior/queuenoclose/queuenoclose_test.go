package queuenoclose

import (
	"reflect"
	"strconv"
	"testing"
	"time"
)

func handle(job string) string { return "ok:" + job }

// process runs ProcessQueue with a bound so a pool that never finishes fails
// the test instead of hanging until the timeout kills the binary.
func process(t *testing.T, jobs []string, workers int) []string {
	t.Helper()

	var got []string
	done := make(chan struct{})
	go func() {
		defer close(done)
		got = ProcessQueue(jobs, workers, handle)
	}()

	select {
	case <-done:
		return got
	case <-time.After(5 * time.Second):
		t.Fatal("ProcessQueue did not return within 5s: the workers are still ranging a queue that was never closed")
		return nil
	}
}

func TestProcessQueue(t *testing.T) {
	cases := []struct {
		name    string
		jobs    []string
		workers int
		want    []string
	}{
		{"two_jobs", []string{"a", "b"}, 2, []string{"ok:a", "ok:b"}},
		{"more_workers_than_jobs", []string{"a"}, 4, []string{"ok:a"}},
		{"single_worker", []string{"p", "q", "r"}, 1, []string{"ok:p", "ok:q", "ok:r"}},
		{"worker_count_floored", []string{"solo"}, 0, []string{"ok:solo"}},
		{"order_preserved", []string{"z", "a", "m"}, 3, []string{"ok:z", "ok:a", "ok:m"}},
		{"empty_queue", nil, 2, []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := process(t, tc.jobs, tc.workers)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ProcessQueue() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestProcessQueueHandlesLargeQueue(t *testing.T) {
	const n = 2000

	jobs := make([]string, n)
	want := make([]string, n)
	for i := range jobs {
		jobs[i] = "j" + strconv.Itoa(i)
		want[i] = handle(jobs[i])
	}

	got := process(t, jobs, 8)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ProcessQueue() returned %d receipts, want %d in queue order", len(got), n)
	}
}
