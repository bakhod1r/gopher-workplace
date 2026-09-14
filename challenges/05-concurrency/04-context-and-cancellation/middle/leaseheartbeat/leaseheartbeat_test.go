package leaseheartbeat

import (
	"context"
	"errors"
	"testing"
)

var (
	errStore = errors.New("etcd: compare failed, lease held by another replica")
	errBatch = errors.New("batch failed: constraint violation")
)

func TestRunLeaderLoop(t *testing.T) {
	cases := []struct {
		name        string
		replica     string // live | cancelled | expired
		batches     int    // batches of work available
		renewFailAt int    // 1-based term whose renewal fails, 0 = never
		workFailAt  int    // 1-based batch that fails, 0 = never
		stepDownAt  int    // 1-based batch after which the caller cancels, 0 = never
		wantDone    int
		wantErr     error
		wantWrapped error
		wantRenews  int
		wantWorks   int
	}{
		{"nothing_to_do", "live", 0, 0, 0, 0, 0, nil, nil, 1, 1},
		{"three_batches", "live", 3, 0, 0, 0, 3, nil, nil, 4, 4},
		{"lease_lost_on_second_term", "live", 5, 2, 0, 0, 1, ErrLeaseLost, errStore, 2, 1},
		{"lease_lost_immediately", "live", 5, 1, 0, 0, 0, ErrLeaseLost, errStore, 1, 0},
		{"batch_failure_stops_loop", "live", 5, 0, 2, 0, 1, errBatch, nil, 2, 2},
		{"operator_steps_replica_down", "live", 5, 0, 0, 1, 1, context.Canceled, nil, 1, 1},
		{"replica_already_stopped", "cancelled", 5, 0, 0, 0, 0, context.Canceled, nil, 0, 0},
		{"shutdown_deadline_expired", "expired", 5, 0, 0, 0, 0, context.DeadlineExceeded, nil, 0, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, stepDown := context.WithCancel(context.Background())
			defer stepDown()
			switch tc.replica {
			case "cancelled":
				stepDown()
			case "expired":
				var stop context.CancelFunc
				ctx, stop = context.WithTimeout(ctx, 0)
				defer stop()
			}

			renews := 0
			renew := func(rctx context.Context) error {
				renews++
				if tc.renewFailAt == renews {
					return errStore
				}
				return nil
			}

			works := 0
			work := func(wctx context.Context) (bool, error) {
				works++
				if tc.workFailAt == works {
					return false, errBatch
				}
				if tc.stepDownAt == works {
					stepDown()
				}
				return works > tc.batches, nil
			}

			done, err := RunLeaderLoop(ctx, renew, work)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("RunLeaderLoop() error = %v, want %v", err, tc.wantErr)
			}
			if tc.wantWrapped != nil && !errors.Is(err, tc.wantWrapped) {
				t.Errorf("RunLeaderLoop() error = %v, want it to also wrap %v", err, tc.wantWrapped)
			}
			if done != tc.wantDone {
				t.Errorf("RunLeaderLoop() batches = %d, want %d", done, tc.wantDone)
			}
			if renews != tc.wantRenews {
				t.Errorf("renew called %d times, want %d", renews, tc.wantRenews)
			}
			if works != tc.wantWorks {
				t.Errorf("work called %d times, want %d", works, tc.wantWorks)
			}
		})
	}
}
