package quorumwrite

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

var errDisk = errors.New("replica refused write: disk full")

func TestWriteWithQuorum(t *testing.T) {
	cases := []struct {
		name        string
		caller      string            // live | cancelled | expired
		replicas    []string          // in order
		behaviour   map[string]string // ack | fail | slow
		quorum      int
		wantAcks    int
		wantErr     error
		wantStarted int64 // -1 to skip: stragglers make the count racy
		wantStrays  int   // slow replicas that must observe cancellation
	}{
		{
			"quorum_of_two_of_three", "live",
			[]string{"eu-1", "eu-2", "eu-3"},
			map[string]string{"eu-1": "ack", "eu-2": "ack", "eu-3": "ack"},
			2, 2, nil, -1, 0,
		},
		{
			"straggler_is_cancelled", "live",
			[]string{"eu-1", "eu-2", "eu-3"},
			map[string]string{"eu-1": "ack", "eu-2": "ack", "eu-3": "slow"},
			2, 2, nil, -1, 1,
		},
		{
			"single_replica_quorum", "live",
			[]string{"eu-1"},
			map[string]string{"eu-1": "ack"},
			1, 1, nil, 1, 0,
		},
		{
			"too_few_acknowledgements", "live",
			[]string{"eu-1", "eu-2", "eu-3"},
			map[string]string{"eu-1": "ack", "eu-2": "fail", "eu-3": "fail"},
			2, 1, ErrNoQuorum, 3, 0,
		},
		{
			"quorum_larger_than_replica_set", "live",
			[]string{"eu-1", "eu-2"},
			map[string]string{"eu-1": "ack", "eu-2": "ack"},
			3, 0, ErrQuorumUnreachable, 0, 0,
		},
		{
			"caller_already_gone", "cancelled",
			[]string{"eu-1", "eu-2"},
			map[string]string{"eu-1": "ack", "eu-2": "ack"},
			1, 0, context.Canceled, 0, 0,
		},
		{
			"write_budget_expired", "expired",
			[]string{"eu-1", "eu-2"},
			map[string]string{"eu-1": "ack", "eu-2": "ack"},
			1, 0, context.DeadlineExceeded, 0, 0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			switch tc.caller {
			case "cancelled":
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			case "expired":
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, 0)
				defer cancel()
			}

			var started atomic.Int64
			strays := make(chan string, len(tc.replicas))
			write := func(wctx context.Context, replica string) error {
				started.Add(1)
				switch tc.behaviour[replica] {
				case "fail":
					return errDisk
				case "slow":
					select {
					case <-wctx.Done():
						strays <- replica
						return wctx.Err()
					case <-time.After(5 * time.Second):
						return errors.New("straggler was never cancelled")
					}
				}
				return nil
			}

			acks, err := WriteWithQuorum(ctx, tc.replicas, tc.quorum, write)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("WriteWithQuorum() error = %v, want %v", err, tc.wantErr)
			}
			if acks != tc.wantAcks {
				t.Errorf("WriteWithQuorum() acks = %d, want %d", acks, tc.wantAcks)
			}
			if tc.wantStarted >= 0 {
				if got := started.Load(); got != tc.wantStarted {
					t.Errorf("%d replica writes started, want %d", got, tc.wantStarted)
				}
			}
			for i := 0; i < tc.wantStrays; i++ {
				select {
				case <-strays:
				case <-time.After(5 * time.Second):
					t.Fatal("a straggler was never cancelled after quorum was reached")
				}
			}
		})
	}
}
