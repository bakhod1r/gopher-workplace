package gatewaystatus

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

var errUpstreamBroke = errors.New("upstream returned garbage")

// reportsContext models a well-behaved client that returns its context error.
func reportsContext(ctx context.Context) error { return ctx.Err() }

func succeeds(_ context.Context) error { return nil }

func breaks(_ context.Context) error { return errUpstreamBroke }

// wrapsContext models a client that annotates the context error on the way out.
func wrapsContext(_ context.Context) error {
	return fmt.Errorf("dial upstream: %w", context.DeadlineExceeded)
}

func wrapsCancel(_ context.Context) error {
	return fmt.Errorf("read body: %w", context.Canceled)
}

func liveRequest() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

func clientGone() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx, cancel
}

func upstreamTooSlow() (context.Context, context.CancelFunc) {
	return context.WithDeadline(context.Background(), time.Unix(0, 0))
}

func TestGatewayStatus(t *testing.T) {
	cases := []struct {
		name    string
		request func() (context.Context, context.CancelFunc)
		call    Upstream
		want    int
	}{
		{"upstream_ok", liveRequest, succeeds, StatusOK},
		{"upstream_broke", liveRequest, breaks, StatusInternalError},
		{"client_closed_connection", clientGone, reportsContext, StatusClientClosed},
		{"upstream_deadline_exceeded", upstreamTooSlow, reportsContext, StatusGatewayTimeout},
		{"wrapped_deadline", liveRequest, wrapsContext, StatusGatewayTimeout},
		{"wrapped_cancel", liveRequest, wrapsCancel, StatusClientClosed},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := tc.request()
			defer cancel()

			if got := GatewayStatus(ctx, tc.call); got != tc.want {
				t.Errorf("GatewayStatus() = %d, want %d", got, tc.want)
			}
		})
	}
}
