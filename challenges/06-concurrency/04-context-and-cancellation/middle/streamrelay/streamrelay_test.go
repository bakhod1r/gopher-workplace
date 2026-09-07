package streamrelay

import (
	"context"
	"errors"
	"testing"
)

var errPipe = errors.New("flush: connection reset by peer")

func TestRelayEvents(t *testing.T) {
	events := []string{"deploy.started", "deploy.progress", "deploy.finished"}

	cases := []struct {
		name          string
		subscriber    string // live | cancelled | expired
		events        []string
		closeFeed     bool
		disconnectAt  int // 1-based event after whose push the subscriber leaves, 0 = never
		failAt        int // 1-based event whose push fails, 0 = never
		wantDelivered int
		wantErr       error
		wantPushes    int
	}{
		{"feed_closed_with_no_events", "live", nil, true, 0, 0, 0, nil, 0},
		{"relays_whole_feed", "live", events, true, 0, 0, 3, nil, 3},
		{"subscriber_disconnects_mid_stream", "live", events, false, 2, 0, 2, context.Canceled, 2},
		{"connection_reset_on_push", "live", events, false, 0, 2, 1, errPipe, 2},
		{"idle_feed_and_gone_subscriber", "cancelled", nil, false, 0, 0, 0, context.Canceled, 0},
		{"stream_budget_expired", "expired", nil, false, 0, 0, 0, context.DeadlineExceeded, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, disconnect := context.WithCancel(context.Background())
			defer disconnect()
			switch tc.subscriber {
			case "cancelled":
				disconnect()
			case "expired":
				var stop context.CancelFunc
				ctx, stop = context.WithTimeout(ctx, 0)
				defer stop()
			}

			feed := make(chan string, len(tc.events)+1)
			for _, event := range tc.events {
				feed <- event
			}
			if tc.closeFeed {
				close(feed)
			}

			pushes := 0
			push := func(pctx context.Context, event string) error {
				pushes++
				if tc.failAt == pushes {
					return errPipe
				}
				if tc.disconnectAt == pushes {
					disconnect()
				}
				return nil
			}

			delivered, err := RelayEvents(ctx, feed, push)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("RelayEvents() error = %v, want %v", err, tc.wantErr)
			}
			if delivered != tc.wantDelivered {
				t.Errorf("RelayEvents() delivered = %d, want %d", delivered, tc.wantDelivered)
			}
			if pushes != tc.wantPushes {
				t.Errorf("push called %d times, want %d", pushes, tc.wantPushes)
			}
		})
	}
}
