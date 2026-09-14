package dispatchcause

import (
	"context"
	"errors"
	"testing"
	"time"
)

var errCarrierRefused = errors.New("carrier refused the batch")

// carrier reports its context error first, like a real client, then returns
// the outcome it was configured with.
func carrier(outcome error, calls *int) RunDispatch {
	return func(ctx context.Context) error {
		*calls++
		if err := ctx.Err(); err != nil {
			return err
		}
		return outcome
	}
}

func openWindow() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

func operatorStopped() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx, cancel
}

func shiftOver() (context.Context, context.CancelFunc) {
	return context.WithDeadline(context.Background(), time.Unix(0, 0))
}

func TestDispatch(t *testing.T) {
	cases := []struct {
		name      string
		ctx       func() (context.Context, context.CancelFunc)
		window    time.Duration
		outcome   error
		wantErr   error
		wantCalls int
	}{
		{"batch_accepted", openWindow, time.Minute, nil, nil, 1},
		{"carrier_refused", openWindow, time.Minute, errCarrierRefused, errCarrierRefused, 1},
		{"window_closed", openWindow, 0, nil, ErrWindowClosed, 1},
		{"operator_cancelled", operatorStopped, time.Minute, nil, context.Canceled, 1},
		{"shift_deadline_passed", shiftOver, time.Minute, nil, context.DeadlineExceeded, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := tc.ctx()
			defer cancel()

			calls := 0
			err := Dispatch(ctx, tc.window, carrier(tc.outcome, &calls))

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Dispatch() = %v, want %v", err, tc.wantErr)
			}
			if calls != tc.wantCalls {
				t.Errorf("carrier called %d times, want %d", calls, tc.wantCalls)
			}
		})
	}
}

func TestDispatchWindowCauseIsNotADeadlineError(t *testing.T) {
	calls := 0
	err := Dispatch(context.Background(), 0, carrier(nil, &calls))

	if !errors.Is(err, ErrWindowClosed) {
		t.Fatalf("Dispatch() = %v, want %v", err, ErrWindowClosed)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Dispatch() = %v, want the window's cause rather than the raw deadline error", err)
	}
}
