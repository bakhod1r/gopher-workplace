package jobdedupe

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

func TestRunSequential(t *testing.T) {
	cases := []struct {
		name    string
		ids     []string
		forget  bool
		wantRun int64
	}{
		{"single_job", []string{"report-1"}, false, 1},
		{"same_job_twice", []string{"report-1", "report-1"}, false, 1},
		{"two_jobs", []string{"report-1", "report-2"}, false, 2},
		{"forget_reruns", []string{"report-1", "report-1"}, true, 2},
		{"three_of_the_same", []string{"r", "r", "r"}, false, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := NewRunner()
			for _, id := range tc.ids {
				got := r.Run(id, func() string { return id + ".pdf" })
				if want := id + ".pdf"; got != want {
					t.Fatalf("Run(%q) = %q, want %q", id, got, want)
				}
				if tc.forget {
					r.Forget(id)
				}
			}
			if got := r.Runs(); got != tc.wantRun {
				t.Errorf("Runs() = %d, want %d", got, tc.wantRun)
			}
		})
	}
}

// TestDuplicateWorkIsCollapsed is the regression test: whole request bursts ask
// for the same report at once, and the expensive build must happen once.
func TestDuplicateWorkIsCollapsed(t *testing.T) {
	const (
		rounds  = 100
		callers = 32
	)
	for round := 0; round < rounds; round++ {
		r := NewRunner()
		var built int64

		start := make(chan struct{})
		got := make([]string, callers)
		var wg sync.WaitGroup
		wg.Add(callers)
		for i := 0; i < callers; i++ {
			go func(i int) {
				defer wg.Done()
				<-start
				got[i] = r.Run("report-1", func() string {
					atomic.AddInt64(&built, 1)
					return "report-1.pdf"
				})
			}(i)
		}
		close(start)
		wg.Wait()

		if built != 1 {
			t.Fatalf("round %d: the report was built %d times, want exactly 1", round, built)
		}
		if n := r.Runs(); n != 1 {
			t.Fatalf("round %d: Runs() = %d, want 1", round, n)
		}
		for i, s := range got {
			if s != "report-1.pdf" {
				t.Fatalf("round %d: caller %d got %q, want report-1.pdf", round, i, s)
			}
		}
	}
}

// TestDistinctJobsRunIndependently makes sure the dedupe is per ID.
func TestDistinctJobsRunIndependently(t *testing.T) {
	const jobs = 16
	r := NewRunner()

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(jobs)
	for i := 0; i < jobs; i++ {
		go func(i int) {
			defer wg.Done()
			<-start
			id := fmt.Sprintf("report-%d", i)
			if got, want := r.Run(id, func() string { return id + ".pdf" }), id+".pdf"; got != want {
				t.Errorf("Run(%q) = %q, want %q", id, got, want)
			}
		}(i)
	}
	close(start)
	wg.Wait()

	if got := r.Runs(); got != jobs {
		t.Errorf("Runs() = %d, want %d", got, jobs)
	}
}
