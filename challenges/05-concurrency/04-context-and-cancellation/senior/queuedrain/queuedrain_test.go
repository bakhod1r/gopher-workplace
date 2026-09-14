package queuedrain

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

var errPoisonMessage = errors.New("poison message")

func msgs(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("msg-%d", i)
	}
	return out
}

func ownedPartition() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

func revokedPartition() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx, cancel
}

func expiredLease() (context.Context, context.CancelFunc) {
	return context.WithDeadline(context.Background(), time.Unix(0, 0))
}

func processing(_ context.CancelFunc, seen *[]string) Handle {
	return func(_ context.Context, msg string) error {
		*seen = append(*seen, msg)
		return nil
	}
}

// rebalancingAtMsg2 models the coordinator revoking the partition while msg-2
// is being processed: that message still completes, the rest must not start.
func rebalancingAtMsg2(revoke context.CancelFunc, seen *[]string) Handle {
	return func(_ context.Context, msg string) error {
		*seen = append(*seen, msg)
		if msg == "msg-2" {
			revoke()
		}
		return nil
	}
}

func poisonedAtMsg3(_ context.CancelFunc, seen *[]string) Handle {
	return func(_ context.Context, msg string) error {
		*seen = append(*seen, msg)
		if msg == "msg-3" {
			return errPoisonMessage
		}
		return nil
	}
}

func TestDrainBatch(t *testing.T) {
	cases := []struct {
		name      string
		partition func() (context.Context, context.CancelFunc)
		msgs      []string
		handle    func(context.CancelFunc, *[]string) Handle
		wantDone  int
		wantErr   error
		wantCalls int
	}{
		{"whole_batch", ownedPartition, msgs(5), processing, 5, nil, 5},
		{"empty_batch", ownedPartition, nil, processing, 0, nil, 0},
		{"partition_already_revoked", revokedPartition, msgs(5), processing, 0, context.Canceled, 0},
		{"lease_expired", expiredLease, msgs(5), processing, 0, context.DeadlineExceeded, 0},
		{"rebalance_mid_batch", ownedPartition, msgs(5), rebalancingAtMsg2, 3, context.Canceled, 3},
		{"poison_message", ownedPartition, msgs(5), poisonedAtMsg3, 3, errPoisonMessage, 4},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := tc.partition()
			defer cancel()

			var seen []string
			done, err := DrainBatch(ctx, tc.msgs, tc.handle(cancel, &seen))

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("DrainBatch() error = %v, want %v", err, tc.wantErr)
			}
			if done != tc.wantDone {
				t.Errorf("DrainBatch() done = %d, want %d", done, tc.wantDone)
			}
			if len(seen) != tc.wantCalls {
				t.Errorf("handler called %d times (%v), want %d", len(seen), seen, tc.wantCalls)
			}
		})
	}
}
