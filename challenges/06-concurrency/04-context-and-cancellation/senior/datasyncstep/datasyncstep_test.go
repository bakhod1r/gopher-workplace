package datasyncstep

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

var (
	errCopyFailed    = errors.New("table copy failed")
	errNoPropagation = errors.New("step context outlived the sync job")
)

// waitLimit bounds every wait: running out is reported as a failure, never
// left to hang.
const waitLimit = 2 * time.Second

func tables(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("table_%d", i)
	}
	return out
}

func scheduledJob() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

func expiredJob() (context.Context, context.CancelFunc) {
	return context.WithDeadline(context.Background(), time.Unix(0, 0))
}

func cancelledJob() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx, cancel
}

// warehouse reports its context error first, like a real client, and fails on
// the table named in failAt.
func warehouse(failAt string, seen *[]string, sawDeadline *bool) ApplyTable {
	return func(ctx context.Context, table string) error {
		*seen = append(*seen, table)
		if _, ok := ctx.Deadline(); ok {
			*sawDeadline = true
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if table == failAt {
			return errCopyFailed
		}
		return nil
	}
}

// stoppedWarehouse models the operator cancelling the job while a table is
// being copied.
func stoppedWarehouse(stop context.CancelFunc, seen *[]string, sawDeadline *bool) ApplyTable {
	return func(ctx context.Context, table string) error {
		*seen = append(*seen, table)
		if _, ok := ctx.Deadline(); ok {
			*sawDeadline = true
		}
		stop()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(waitLimit):
			return errNoPropagation
		}
	}
}

func TestSyncerSyncTables(t *testing.T) {
	cases := []struct {
		name       string
		job        func() (context.Context, context.CancelFunc)
		tables     []string
		failAt     string
		stopping   bool
		wantSynced int
		wantErr    error
		wantCalls  int
	}{
		{"all_tables", scheduledJob, tables(3), "", false, 3, nil, 3},
		{"no_tables", scheduledJob, nil, "", false, 0, nil, 0},
		{"copy_fails", scheduledJob, tables(3), "table_1", false, 1, errCopyFailed, 2},
		{"job_deadline_already_past", expiredJob, tables(3), "", false, 0, context.DeadlineExceeded, 1},
		{"job_already_cancelled", cancelledJob, tables(3), "", false, 0, context.Canceled, 1},
		{"operator_stops_the_job", scheduledJob, tables(3), "", true, 0, context.Canceled, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := tc.job()
			defer cancel()

			var seen []string
			sawDeadline := false
			apply := warehouse(tc.failAt, &seen, &sawDeadline)
			if tc.stopping {
				apply = stoppedWarehouse(cancel, &seen, &sawDeadline)
			}

			synced, err := NewSyncer(apply).SyncTables(ctx, tc.tables, time.Hour)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("SyncTables() error = %v, want %v", err, tc.wantErr)
			}
			if synced != tc.wantSynced {
				t.Errorf("SyncTables() synced = %d, want %d", synced, tc.wantSynced)
			}
			if len(seen) != tc.wantCalls {
				t.Errorf("warehouse called %d times (%v), want %d", len(seen), seen, tc.wantCalls)
			}
			if len(seen) > 0 && !sawDeadline {
				t.Error("step context carried no deadline, want the per-table budget applied")
			}
		})
	}
}
