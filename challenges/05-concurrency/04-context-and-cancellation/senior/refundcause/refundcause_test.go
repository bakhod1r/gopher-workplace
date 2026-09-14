package refundcause

import (
	"context"
	"errors"
	"testing"
	"time"
)

var errLedgerDown = errors.New("ledger unavailable")

func okStep(calls *int) Step {
	return func(ctx context.Context) error {
		*calls++
		return ctx.Err()
	}
}

func failingStep(err error, calls *int) Step {
	return func(ctx context.Context) error {
		*calls++
		if cerr := ctx.Err(); cerr != nil {
			return cerr
		}
		return err
	}
}

func liveCheckout() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

func abandonedCheckout() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx, cancel
}

func expiredCheckout() (context.Context, context.CancelFunc) {
	return context.WithDeadline(context.Background(), time.Unix(0, 0))
}

func TestIssueRefund(t *testing.T) {
	cases := []struct {
		name      string
		checkout  func() (context.Context, context.CancelFunc)
		steps     func(*int) []Step
		wantErr   error
		wantCalls int
	}{
		{"refund_issued", liveCheckout,
			func(c *int) []Step { return []Step{okStep(c), okStep(c), okStep(c)} }, nil, 3},
		{"no_steps", liveCheckout,
			func(c *int) []Step { return nil }, nil, 0},
		{"duplicate_refund", liveCheckout,
			func(c *int) []Step { return []Step{okStep(c), failingStep(ErrDuplicateRefund, c), okStep(c)} },
			ErrDuplicateRefund, 2},
		{"ledger_down_on_first_step", liveCheckout,
			func(c *int) []Step { return []Step{failingStep(errLedgerDown, c), okStep(c)} },
			errLedgerDown, 1},
		{"checkout_abandoned", abandonedCheckout,
			func(c *int) []Step { return []Step{okStep(c), okStep(c)} }, context.Canceled, 1},
		{"checkout_expired", expiredCheckout,
			func(c *int) []Step { return []Step{okStep(c), okStep(c)} }, context.DeadlineExceeded, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := tc.checkout()
			defer cancel()

			calls := 0
			err := IssueRefund(ctx, tc.steps(&calls))

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("IssueRefund() = %v, want %v", err, tc.wantErr)
			}
			if calls != tc.wantCalls {
				t.Errorf("steps called %d times, want %d", calls, tc.wantCalls)
			}
		})
	}
}
