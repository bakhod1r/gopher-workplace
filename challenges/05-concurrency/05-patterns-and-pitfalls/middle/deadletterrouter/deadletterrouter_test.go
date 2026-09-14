package deadletterrouter

import (
	"errors"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

var errPoison = errors.New("handler rejected job")

// handle fails for any job whose name starts with "poison".
func handle(job string) error {
	if strings.HasPrefix(job, "poison") {
		return errPoison
	}
	return nil
}

func TestRouteJobs(t *testing.T) {
	cases := []struct {
		name    string
		jobs    []string
		workers int
		want    RouteReport
	}{
		{"one_of_each", []string{"a", "poison-b"}, 2,
			RouteReport{Acked: []string{"a"}, DeadLettered: []string{"poison-b"}}},
		{"all_acked", []string{"c", "a", "b"}, 3,
			RouteReport{Acked: []string{"a", "b", "c"}, DeadLettered: []string{}}},
		{"all_poisoned", []string{"poison-b", "poison-a"}, 2,
			RouteReport{Acked: []string{}, DeadLettered: []string{"poison-a", "poison-b"}}},
		{"single_worker", []string{"a", "poison-b", "c"}, 1,
			RouteReport{Acked: []string{"a", "c"}, DeadLettered: []string{"poison-b"}}},
		{"worker_count_floored", []string{"a"}, 0,
			RouteReport{Acked: []string{"a"}, DeadLettered: []string{}}},
		{"empty_queue", nil, 4,
			RouteReport{Acked: []string{}, DeadLettered: []string{}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := RouteJobs(tc.jobs, tc.workers, handle)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("RouteJobs() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestRouteJobsSurvivesAPoisonBurst(t *testing.T) {
	const n = 800

	jobs := make([]string, n)
	poisoned := 0
	for i := range jobs {
		// A long, contiguous burst of failures in the middle of the queue.
		if i >= 200 && i < 600 {
			jobs[i] = "poison-" + strconv.Itoa(i)
			poisoned++
			continue
		}
		jobs[i] = "job-" + strconv.Itoa(i)
	}

	var calls atomic.Int64
	got := RouteJobs(jobs, 6, func(job string) error {
		calls.Add(1)
		return handle(job)
	})

	if calls.Load() != int64(n) {
		t.Fatalf("handle called %d times, want %d", calls.Load(), n)
	}
	if len(got.DeadLettered) != poisoned {
		t.Errorf("dead-lettered %d jobs, want %d", len(got.DeadLettered), poisoned)
	}
	if total := len(got.Acked) + len(got.DeadLettered); total != n {
		t.Fatalf("report covers %d jobs, want %d", total, n)
	}
	for i := 1; i < len(got.Acked); i++ {
		if got.Acked[i-1] > got.Acked[i] {
			t.Fatalf("acked not sorted: %q before %q", got.Acked[i-1], got.Acked[i])
		}
	}
}
