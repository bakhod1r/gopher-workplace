package cardhold

import (
	"context"
	"errors"
	"testing"
	"time"
)

var errNetworkDown = errors.New("card network unavailable")

// waitLimit bounds every wait: running out is reported as a failure, never
// left to hang.
const waitLimit = 2 * time.Second

func settles(seen *error, calls *int) Release {
	return func(ctx context.Context) error {
		*calls++
		*seen = ctx.Err()
		return nil
	}
}

func failing(seen *error, calls *int) Release {
	return func(ctx context.Context) error {
		*calls++
		*seen = ctx.Err()
		return errNetworkDown
	}
}

func finished(h *CardHold) bool {
	select {
	case <-h.Done():
		return true
	case <-time.After(waitLimit):
		return false
	}
}

func TestCardHoldClose(t *testing.T) {
	cases := []struct {
		name       string
		release    func(*error, *int) Release
		closes     int
		wantErr    error
		wantCalls  int
		wantHoldEr error
	}{
		{"settled", settles, 1, nil, 1, context.Canceled},
		{"network_down", failing, 1, errNetworkDown, 1, context.Canceled},
		{"double_close_is_safe", settles, 2, nil, 1, context.Canceled},
		{"double_close_after_failure", failing, 2, nil, 1, context.Canceled},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checkout, cancelCheckout := context.WithCancel(context.Background())
			defer cancelCheckout()

			calls := 0
			var seen error = errors.New("release never ran")
			hold := OpenHold(checkout, time.Hour, tc.release(&seen, &calls))

			var err error
			for i := 0; i < tc.closes; i++ {
				err = hold.Close()
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Close() = %v, want %v", err, tc.wantErr)
			}
			if calls != tc.wantCalls {
				t.Errorf("release called %d times, want %d", calls, tc.wantCalls)
			}
			if seen != nil {
				t.Errorf("release saw ctx.Err() = %v, want nil — the hold must still be live while it settles", seen)
			}
			if !finished(hold) {
				t.Fatal("hold context still open after Close, want it finished — the hold's cancel func leaked")
			}
			if got := hold.Err(); !errors.Is(got, tc.wantHoldEr) {
				t.Errorf("hold.Err() = %v, want %v", got, tc.wantHoldEr)
			}
		})
	}
}

func TestCardHoldContext(t *testing.T) {
	t.Run("ttl_is_applied", func(t *testing.T) {
		calls := 0
		var seen error
		hold := OpenHold(context.Background(), time.Hour, settles(&seen, &calls))
		defer hold.Close()
		if _, ok := hold.ctx.Deadline(); !ok {
			t.Error("hold context carries no deadline, want the TTL applied")
		}
	})

	t.Run("checkout_cancel_reaches_the_hold", func(t *testing.T) {
		checkout, cancelCheckout := context.WithCancel(context.Background())
		calls := 0
		var seen error
		hold := OpenHold(checkout, time.Hour, settles(&seen, &calls))
		cancelCheckout()
		if !finished(hold) {
			t.Fatal("hold context still open after the checkout was cancelled")
		}
		if got := hold.Err(); !errors.Is(got, context.Canceled) {
			t.Errorf("hold.Err() = %v, want %v", got, context.Canceled)
		}
	})
}
