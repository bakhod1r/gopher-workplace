package webhookdispatch

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

var (
	errRejected = errors.New("subscriber returned 500")
	errStuck    = errors.New("delivery was never cancelled")
)

const badEndpoint = "https://bad.example/hook"

func TestDispatchEvent(t *testing.T) {
	cases := []struct {
		name          string
		request       string // live | cancelled | expired
		endpoints     []string
		goodBlocks    bool
		wantErr       error
		wantCalls     int64
		wantCancelled int64
	}{
		{"no_subscribers", "live", nil, false, nil, 0, 0},
		{"every_subscriber_accepts", "live", []string{"a", "b", "c"}, false, nil, 3, 0},
		{"first_subscriber_rejects", "live", []string{badEndpoint, "a", "b"}, true, errRejected, 3, 2},
		{"last_subscriber_rejects", "live", []string{"a", "b", badEndpoint}, true, errRejected, 3, 2},
		{"client_already_gone", "cancelled", []string{"a", "b"}, false, context.Canceled, 0, 0},
		{"request_budget_expired", "expired", []string{"a", "b"}, false, context.DeadlineExceeded, 0, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			switch tc.request {
			case "cancelled":
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			case "expired":
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, 0)
				defer cancel()
			}

			var calls, cancelled atomic.Int64
			deliver := func(dctx context.Context, endpoint string) error {
				calls.Add(1)
				if endpoint == badEndpoint {
					return errRejected
				}
				if !tc.goodBlocks {
					return nil
				}
				select {
				case <-dctx.Done():
					cancelled.Add(1)
					return dctx.Err()
				case <-time.After(5 * time.Second):
					return errStuck
				}
			}

			err := DispatchEvent(ctx, tc.endpoints, deliver)
			if errors.Is(err, errStuck) {
				t.Fatal("siblings kept delivering after one subscriber failed: they share no cancellable context")
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("DispatchEvent() = %v, want %v", err, tc.wantErr)
			}
			if got := calls.Load(); got != tc.wantCalls {
				t.Errorf("deliver called %d times, want %d", got, tc.wantCalls)
			}
			if got := cancelled.Load(); got != tc.wantCancelled {
				t.Errorf("%d deliveries observed cancellation, want %d", got, tc.wantCancelled)
			}
		})
	}
}
