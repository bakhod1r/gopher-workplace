package drainskipsinflight

import (
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func handle(job string) string { return "ok:" + job }

func closedShutdown() chan struct{} {
	ch := make(chan struct{})
	close(ch)
	return ch
}

func TestDrainQueue(t *testing.T) {
	open := make(chan struct{})
	defer close(open)

	cases := []struct {
		name     string
		shutdown <-chan struct{}
		jobs     []string
		workers  int
		want     DrainReport
	}{
		{"full_run", open, []string{"a", "b"}, 2,
			DrainReport{Done: []string{"ok:a", "ok:b"}, Skipped: []string{}}},
		{"sorted_report", open, []string{"z", "a", "m"}, 3,
			DrainReport{Done: []string{"ok:a", "ok:m", "ok:z"}, Skipped: []string{}}},
		{"single_worker", open, []string{"p", "q"}, 1,
			DrainReport{Done: []string{"ok:p", "ok:q"}, Skipped: []string{}}},
		{"worker_count_floored", open, []string{"solo"}, 0,
			DrainReport{Done: []string{"ok:solo"}, Skipped: []string{}}},
		{"empty_queue", open, nil, 2,
			DrainReport{Done: []string{}, Skipped: []string{}}},
		{"shutdown_before_start", closedShutdown(), []string{"a", "b", "c"}, 3,
			DrainReport{Done: []string{}, Skipped: []string{"a", "b", "c"}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := DrainQueue(tc.shutdown, tc.jobs, tc.workers, handle)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("DrainQueue() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

// TestDrainQueueAccountsForEveryJob fires the deploy signal while the pool is
// mid-run. Everything already handed out must still be finished, so the two
// report slices together must still cover the whole queue.
func TestDrainQueueAccountsForEveryJob(t *testing.T) {
	const n = 400

	jobs := make([]string, n)
	for i := range jobs {
		jobs[i] = "job-" + strconv.Itoa(i)
	}

	shutdown := make(chan struct{})
	var once sync.Once

	got := DrainQueue(shutdown, jobs, 4, func(job string) string {
		once.Do(func() { close(shutdown) })
		return handle(job)
	})

	seen := make(map[string]int, n)
	for _, d := range got.Done {
		seen[strings.TrimPrefix(d, "ok:")]++
	}
	for _, s := range got.Skipped {
		seen[s]++
	}

	if total := len(got.Done) + len(got.Skipped); total != n {
		t.Fatalf("report covers %d jobs, want %d — jobs already handed to a worker were dropped", total, n)
	}
	for _, job := range jobs {
		if seen[job] != 1 {
			t.Fatalf("job %q appears %d times in the report, want exactly 1", job, seen[job])
		}
	}
}
