package ledgerbatch

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

var (
	errLedgerRejected = errors.New("ledger rejected the batch")
	errNoPropagation  = errors.New("batch context outlived the run")
)

// waitLimit bounds every wait: running out is reported as a failure, never
// left to hang.
const waitLimit = 2 * time.Second

func batches(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("batch-%d", i)
	}
	return out
}

func liveRun() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

func abandonedRun() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx, cancel
}

func expiredRun() (context.Context, context.CancelFunc) {
	return context.WithDeadline(context.Background(), time.Unix(0, 0))
}

// ledger reports its context error first, the way a real client does, and
// refuses the batch named in rejectAt.
func ledger(rejectAt string, seen *[]string, sawDeadline *bool) PostBatch {
	return func(ctx context.Context, batch string) error {
		*seen = append(*seen, batch)
		if _, ok := ctx.Deadline(); ok {
			*sawDeadline = true
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if batch == rejectAt {
			return errLedgerRejected
		}
		return nil
	}
}

// haltingLedger models the run being abandoned while a batch is in flight: it
// stops the run and then waits for that to reach its own context.
func haltingLedger(halt context.CancelFunc, seen *[]string, sawDeadline *bool) PostBatch {
	return func(ctx context.Context, batch string) error {
		*seen = append(*seen, batch)
		if _, ok := ctx.Deadline(); ok {
			*sawDeadline = true
		}
		halt()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(waitLimit):
			return errNoPropagation
		}
	}
}

func TestPostBatches(t *testing.T) {
	cases := []struct {
		name       string
		run        func() (context.Context, context.CancelFunc)
		batches    []string
		rejectAt   string
		halting    bool
		wantPosted int
		wantErr    error
		wantCalls  int
	}{
		{"all_batches", liveRun, batches(3), "", false, 3, nil, 3},
		{"no_batches", liveRun, nil, "", false, 0, nil, 0},
		{"ledger_rejects", liveRun, batches(3), "batch-1", false, 1, errLedgerRejected, 2},
		{"run_budget_spent", expiredRun, batches(3), "", false, 0, context.DeadlineExceeded, 1},
		{"run_already_abandoned", abandonedRun, batches(3), "", false, 0, context.Canceled, 1},
		{"run_abandoned_mid_batch", liveRun, batches(3), "", true, 0, context.Canceled, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := tc.run()
			defer cancel()

			var seen []string
			sawDeadline := false
			post := ledger(tc.rejectAt, &seen, &sawDeadline)
			if tc.halting {
				post = haltingLedger(cancel, &seen, &sawDeadline)
			}

			posted, err := PostBatches(ctx, tc.batches, time.Hour, post)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("PostBatches() error = %v, want %v", err, tc.wantErr)
			}
			if posted != tc.wantPosted {
				t.Errorf("PostBatches() posted = %d, want %d", posted, tc.wantPosted)
			}
			if len(seen) != tc.wantCalls {
				t.Errorf("ledger called %d times (%v), want %d", len(seen), seen, tc.wantCalls)
			}
			if len(seen) > 0 && !sawDeadline {
				t.Error("batch context carried no deadline, want the per-batch budget applied")
			}
		})
	}
}
