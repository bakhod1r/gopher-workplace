package throttlegate

import (
	"context"
	"errors"
	"testing"
)

var errQuery = errors.New("analytics: query planner out of memory")

func TestRunThrottled(t *testing.T) {
	cases := []struct {
		name      string
		client    string // live | cancelled | expired
		capacity  int
		free      int
		queryFail bool
		wantRows  string
		wantErr   error
		wantRuns  int
		wantFree  int
	}{
		{"permit_available", "live", 2, 2, false, "12 rows", nil, 1, 2},
		{"last_permit_taken_and_returned", "live", 2, 1, false, "12 rows", nil, 1, 1},
		{"failed_query_still_releases", "live", 2, 1, true, "", errQuery, 1, 1},
		{"saturated_and_client_leaves", "cancelled", 2, 0, false, "", context.Canceled, 0, 0},
		{"saturated_and_budget_expires", "expired", 2, 0, false, "", context.DeadlineExceeded, 0, 0},
		{"client_gone_before_admission", "cancelled", 2, 2, false, "", context.Canceled, 0, 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			switch tc.client {
			case "cancelled":
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			case "expired":
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, 0)
				defer cancel()
			}

			slots := make(chan struct{}, tc.capacity)
			for i := 0; i < tc.free; i++ {
				slots <- struct{}{}
			}

			runs := 0
			querySawErr := error(nil)
			query := func(qctx context.Context) (string, error) {
				runs++
				querySawErr = qctx.Err()
				if len(slots) != tc.free-1 {
					t.Errorf("while the query runs %d permits are free, want %d", len(slots), tc.free-1)
				}
				if tc.queryFail {
					return "", errQuery
				}
				return "12 rows", nil
			}

			rows, err := RunThrottled(ctx, slots, query)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("RunThrottled() error = %v, want %v", err, tc.wantErr)
			}
			if rows != tc.wantRows {
				t.Errorf("RunThrottled() rows = %q, want %q", rows, tc.wantRows)
			}
			if runs != tc.wantRuns {
				t.Errorf("query ran %d times, want %d", runs, tc.wantRuns)
			}
			if got := len(slots); got != tc.wantFree {
				t.Errorf("%d permits free afterwards, want %d", got, tc.wantFree)
			}
			if runs > 0 && querySawErr != nil {
				t.Errorf("query context Err() = %v, want nil", querySawErr)
			}
		})
	}
}
