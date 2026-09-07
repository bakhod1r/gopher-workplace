package jobsupervisor

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

var (
	errRateFeed = errors.New("currency rate feed returned no quotes")
	errStuck    = errors.New("sibling job was never cancelled")
)

func TestSuperviseNightlyClose(t *testing.T) {
	cases := []struct {
		name          string
		run           string // live | cancelled | expired
		jobs          []string
		failing       string // name of the job that fails, "" = none
		wantFailed    string
		wantErr       error
		wantStarted   int64
		wantCancelled int64
	}{
		{"no_jobs_scheduled", "live", nil, "", "", nil, 0, 0},
		{"every_job_finishes", "live", []string{"rates", "invoices", "ledger"}, "", "", nil, 3, 0},
		{"first_job_fails", "live", []string{"rates", "invoices", "ledger"}, "rates", "rates", errRateFeed, 3, 2},
		{"last_job_fails", "live", []string{"rates", "invoices", "ledger"}, "ledger", "ledger", errRateFeed, 3, 2},
		{"run_already_abandoned", "cancelled", []string{"rates", "invoices"}, "", "", context.Canceled, 0, 0},
		{"nightly_window_expired", "expired", []string{"rates", "invoices"}, "", "", context.DeadlineExceeded, 0, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			switch tc.run {
			case "cancelled":
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			case "expired":
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, 0)
				defer cancel()
			}

			var started, cancelled atomic.Int64
			jobs := make([]Job, 0, len(tc.jobs))
			for _, name := range tc.jobs {
				jobs = append(jobs, Job{
					Name: name,
					Run: func(jctx context.Context) error {
						started.Add(1)
						if name == tc.failing {
							return errRateFeed
						}
						if tc.failing == "" {
							return nil
						}
						select {
						case <-jctx.Done():
							cancelled.Add(1)
							return jctx.Err()
						case <-time.After(5 * time.Second):
							return errStuck
						}
					},
				})
			}

			failed, err := SuperviseNightlyClose(ctx, jobs)
			if errors.Is(err, errStuck) {
				t.Fatal("siblings kept running after a job failed: they were not given a cancellable context")
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("SuperviseNightlyClose() error = %v, want %v", err, tc.wantErr)
			}
			if failed != tc.wantFailed {
				t.Errorf("SuperviseNightlyClose() failed job = %q, want %q", failed, tc.wantFailed)
			}
			if got := started.Load(); got != tc.wantStarted {
				t.Errorf("%d jobs started, want %d", got, tc.wantStarted)
			}
			if got := cancelled.Load(); got != tc.wantCancelled {
				t.Errorf("%d jobs observed cancellation, want %d", got, tc.wantCancelled)
			}
		})
	}
}
