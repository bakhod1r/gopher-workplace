package jobfanin

import (
	"fmt"
	"testing"
	"time"
)

func cost(job string) int64 { return int64(len(job)) }

func jobs(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("job-%06d", i)
	}
	return out
}

type result struct {
	total    int64
	rejected int
}

// call runs the function under test with a bounded wait, so a WaitGroup that
// never reaches zero is reported as a failure instead of hanging the binary.
func call(t *testing.T, in []string) result {
	t.Helper()
	done := make(chan result, 1)
	go func() {
		total, rejected := RunJobs(in, cost)
		done <- result{total, rejected}
	}()
	select {
	case r := <-done:
		return r
	case <-time.After(5 * time.Second):
		t.Fatal("RunJobs did not return: the WaitGroup counter never reached zero")
		return result{}
	}
}

func TestRunJobs(t *testing.T) {
	cases := []struct {
		name         string
		jobs         []string
		wantTotal    int64
		wantRejected int
	}{
		{"empty", nil, 0, 0},
		{"single", []string{"abc"}, 3, 0},
		{"all_valid", jobs(64), 64 * 10, 0},
		{"one_rejected", []string{"abc", ""}, 3, 1},
		{"only_whitespace", []string{"   ", "\t"}, 0, 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := call(t, tc.jobs)
			if got.total != tc.wantTotal {
				t.Errorf("total = %d, want %d", got.total, tc.wantTotal)
			}
			if got.rejected != tc.wantRejected {
				t.Errorf("rejected = %d, want %d", got.rejected, tc.wantRejected)
			}
		})
	}
}

// TestRunJobsUnderLoad is the graded constraint: a batch of 50,000 jobs with a
// scatter of malformed ones must still complete. A worker that returns early
// without releasing its slot in the WaitGroup wedges the whole run.
func TestRunJobsUnderLoad(t *testing.T) {
	const n = 50_000

	in := jobs(n)
	for i := 0; i < n; i += 1000 {
		in[i] = ""
	}
	wantRejected := n / 1000
	wantTotal := int64((n - wantRejected) * 10)

	got := call(t, in)
	if got.rejected != wantRejected {
		t.Errorf("rejected = %d, want %d", got.rejected, wantRejected)
	}
	if got.total != wantTotal {
		t.Errorf("total = %d, want %d", got.total, wantTotal)
	}
}
