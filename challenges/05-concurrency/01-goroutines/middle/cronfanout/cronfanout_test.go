package cronfanout

import (
	"errors"
	"reflect"
	"sync/atomic"
	"testing"
)

var errJobFailed = errors.New("job exited non-zero")

// scheduler fails every run of a job named "flaky" and every odd attempt of
// "half".
func scheduler(calls *int64) func(string, int) error {
	return func(job string, attempt int) error {
		atomic.AddInt64(calls, 1)
		switch job {
		case "flaky":
			return errJobFailed
		case "half":
			if attempt%2 == 1 {
				return errJobFailed
			}
		}
		return nil
	}
}

func TestFireJobs(t *testing.T) {
	cases := []struct {
		name string
		jobs []Job
		want []Result
	}{
		{"all_runs_ok", []Job{{"rollup", 2}}, []Result{{"rollup", 2, 0}}},
		{"all_runs_fail", []Job{{"flaky", 3}}, []Result{{"flaky", 0, 3}}},
		{"mixed_within_one_job", []Job{{"half", 4}}, []Result{{"half", 2, 2}}},
		{"several_jobs_in_order", []Job{{"flaky", 1}, {"rollup", 2}, {"half", 2}},
			[]Result{{"flaky", 0, 1}, {"rollup", 2, 0}, {"half", 1, 1}}},
		{"zero_runs_still_reported", []Job{{"paused", 0}, {"rollup", 1}},
			[]Result{{"paused", 0, 0}, {"rollup", 1, 0}}},
		{"negative_runs", []Job{{"broken", -3}}, []Result{{"broken", 0, 0}}},
		{"no_jobs", nil, []Result{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls int64
			got := FireJobs(tc.jobs, scheduler(&calls))
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("FireJobs(%v) = %v, want %v", tc.jobs, got, tc.want)
			}
			var want int64
			for _, j := range tc.jobs {
				if j.Runs > 0 {
					want += int64(j.Runs)
				}
			}
			if calls != want {
				t.Errorf("run called %d times, want %d", calls, want)
			}
		})
	}
}
