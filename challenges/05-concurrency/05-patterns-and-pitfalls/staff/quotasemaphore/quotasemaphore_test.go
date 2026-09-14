package quotasemaphore

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var errJobFailed = errors.New("job failed")

const (
	jobCount = 100_000
	quota    = 4
)

// runAll runs every job through the limiter from callers goroutines and
// reports whether the whole run finished inside the bounded wait. A limiter
// that loses permits stalls instead of hanging the test.
func runAll(t *testing.T, l *Limiter, jobs int, callers int, job func(i int) Job) (int64, int64, bool) {
	t.Helper()

	var ok, failed atomic.Int64
	work := make(chan int, jobs)
	for i := 0; i < jobs; i++ {
		work <- i
	}
	close(work)

	var wg sync.WaitGroup
	for c := 0; c < callers; c++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range work {
				if err := l.Do(job(i)); err != nil {
					failed.Add(1)
				} else {
					ok.Add(1)
				}
			}
		}()
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return ok.Load(), failed.Load(), true
	case <-time.After(5 * time.Second):
		return ok.Load(), failed.Load(), false
	}
}

func TestLimiterReturnsEveryPermit(t *testing.T) {
	cases := []struct {
		name      string
		limit     int
		jobs      int
		callers   int
		failEvery int
	}{
		{"all_succeed", 4, 1_000, 8, 0},
		{"all_fail", 4, 1_000, 8, 1},
		{"every_third_fails", 4, 1_000, 8, 3},
		{"single_permit", 1, 500, 8, 2},
		{"limit_below_one", 0, 500, 4, 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := NewLimiter(tc.limit)
			job := func(i int) Job {
				return func() error {
					if tc.failEvery > 0 && i%tc.failEvery == 0 {
						return errJobFailed
					}
					return nil
				}
			}

			ok, failed, finished := runAll(t, l, tc.jobs, tc.callers, job)
			if !finished {
				t.Fatalf("run stalled after %d successes and %d failures of %d jobs — permits were not returned on the error path", ok, failed, tc.jobs)
			}
			if ok+failed != int64(tc.jobs) {
				t.Errorf("%d jobs ran, want %d", ok+failed, tc.jobs)
			}
		})
	}
}

func TestLimiterHoldsTheQuotaUnderLoad(t *testing.T) {
	l := NewLimiter(quota)
	job := func(i int) Job {
		return func() error {
			if i%3 == 0 {
				return errJobFailed
			}
			return nil
		}
	}

	ok, failed, finished := runAll(t, l, jobCount, 64, job)
	if !finished {
		t.Fatalf("run stalled after %d successes and %d failures of %d jobs — the quota leaked permits", ok, failed, jobCount)
	}
	if ok+failed != jobCount {
		t.Fatalf("%d jobs ran, want %d", ok+failed, jobCount)
	}
	if peak := l.Peak(); peak > quota {
		t.Errorf("peak concurrency = %d, want at most %d", peak, quota)
	}
	if peak := l.Peak(); peak < 2 {
		t.Errorf("peak concurrency = %d, want the quota to actually be used", peak)
	}
}
