package jobdispatch

import (
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

// drain ranges over the results with a bounded wait, so a channel that is
// never closed fails the test instead of hanging until the suite times out.
func drain(t *testing.T, results <-chan string) []string {
	t.Helper()

	done := make(chan []string, 1)
	go func() {
		var got []string
		for r := range results {
			got = append(got, r)
		}
		done <- got
	}()

	select {
	case got := <-done:
		sort.Strings(got)
		return got
	case <-time.After(3 * time.Second):
		t.Fatal("ranging over the results never finished: the channel is not closed")
		return nil
	}
}

func TestDispatchJobs(t *testing.T) {
	cases := []struct {
		name    string
		jobs    []string
		workers int
		want    []string
	}{
		{"two_jobs_two_workers", []string{"j1", "j2"}, 2, []string{"J1", "J2"}},
		{"more_workers_than_jobs", []string{"j1"}, 5, []string{"J1"}},
		{"no_jobs", nil, 3, nil},
		{"single_worker", []string{"a", "b", "c"}, 1, []string{"A", "B", "C"}},
		{"zero_workers_means_one", []string{"a", "b"}, 0, []string{"A", "B"}},
		{"many_jobs", []string{"a", "b", "c", "d", "e", "f"}, 3, []string{"A", "B", "C", "D", "E", "F"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := drain(t, DispatchJobs(tc.jobs, tc.workers, strings.ToUpper))
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("results = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestResultsChannelIsClosed(t *testing.T) {
	results := DispatchJobs([]string{"j1", "j2"}, 2, strings.ToUpper)
	drain(t, results)

	select {
	case _, open := <-results:
		if open {
			t.Error("results channel was not closed")
		}
	case <-time.After(time.Second):
		t.Fatal("receiving from the drained results channel blocked: it was never closed")
	}
}

func TestEveryJobProducesOneResult(t *testing.T) {
	jobs := make([]string, 200)
	for i := range jobs {
		jobs[i] = "j" + strconv.Itoa(i)
	}
	got := drain(t, DispatchJobs(jobs, 8, strings.ToUpper))
	if len(got) != 200 {
		t.Errorf("got %d results, want 200", len(got))
	}
}
