package shipmentpoll

import (
	"context"
	"errors"
	"testing"
	"time"
)

var errCarrierDown = errors.New("carrier API unavailable")

// ticksFor returns a channel already holding n ticks and nothing more, so the
// poll loop can never block waiting for one that will not come.
func ticksFor(n int) chan struct{} {
	ch := make(chan struct{}, n)
	for i := 0; i < n; i++ {
		ch <- struct{}{}
	}
	return ch
}

// carrier answers with statuses in order, and gives up (cancelling the poll)
// once it has none left.
func carrier(statuses []string, giveUp context.CancelFunc, calls *int) CheckStatus {
	return func(ctx context.Context) (string, error) {
		i := *calls
		*calls++
		if i >= len(statuses) {
			giveUp()
			return "in_transit", nil
		}
		if statuses[i] == "error" {
			return "", errCarrierDown
		}
		if i == len(statuses)-1 && statuses[i] != "delivered" {
			giveUp()
		}
		return statuses[i], nil
	}
}

func livePoll() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

func abandonedPoll() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx, cancel
}

func expiredPoll() (context.Context, context.CancelFunc) {
	return context.WithDeadline(context.Background(), time.Unix(0, 0))
}

func TestPollShipment(t *testing.T) {
	cases := []struct {
		name       string
		poll       func() (context.Context, context.CancelFunc)
		ticks      int
		closeTicks bool
		statuses   []string
		want       string
		wantErr    error
		wantCalls  int
	}{
		{"delivered", livePoll, 3, false, []string{"in_transit", "out_for_delivery", "delivered"}, "delivered", nil, 3},
		{"delivered_on_first_tick", livePoll, 3, false, []string{"delivered"}, "delivered", nil, 1},
		{"poll_abandoned_mid_flight", livePoll, 2, false, []string{"in_transit", "out_for_delivery"}, "out_for_delivery", context.Canceled, 2},
		{"poll_already_abandoned", abandonedPoll, 0, false, []string{"delivered"}, "unknown", context.Canceled, 0},
		{"poll_budget_expired", expiredPoll, 0, false, []string{"delivered"}, "unknown", context.DeadlineExceeded, 0},
		{"ticker_shut_down", livePoll, 0, true, []string{"delivered"}, "unknown", ErrPollingStopped, 0},
		{"carrier_error", livePoll, 2, false, []string{"error"}, "unknown", errCarrierDown, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := tc.poll()
			defer cancel()

			ticks := ticksFor(tc.ticks)
			if tc.closeTicks {
				close(ticks)
			}
			calls := 0

			got, err := PollShipment(ctx, ticks, carrier(tc.statuses, cancel, &calls))

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("PollShipment() error = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("PollShipment() = %q, want %q", got, tc.want)
			}
			if calls != tc.wantCalls {
				t.Errorf("carrier called %d times, want %d", calls, tc.wantCalls)
			}
		})
	}
}
