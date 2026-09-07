package subscriptionmerge

import (
	"context"
	"errors"
	"testing"
)

var errProtocol = errors.New("websocket: invalid frame")

func TestServeSubscription(t *testing.T) {
	cases := []struct {
		name        string
		client      string // live | cancelled | expired
		shutdown    string // live | started
		mode        string // ok | fail | shutdown-then-wait | disconnect-then-wait
		wantErr     error
		wantWrapped error
		wantNoWrap  error
		wantServed  bool
	}{
		{"subscription_ends_normally", "live", "live", "ok", nil, nil, nil, true},
		{"protocol_error_passes_through", "live", "live", "fail", errProtocol, nil, nil, true},
		{"server_shuts_down_mid_stream", "live", "live", "shutdown-then-wait", ErrServerShutdown, context.Canceled, nil, true},
		{"client_disconnects_mid_stream", "live", "live", "disconnect-then-wait", context.Canceled, nil, ErrServerShutdown, true},
		{"shutdown_already_started", "live", "started", "ok", ErrServerShutdown, context.Canceled, nil, false},
		{"client_already_gone", "cancelled", "live", "ok", context.Canceled, nil, ErrServerShutdown, false},
		{"connection_budget_expired", "expired", "live", "ok", context.DeadlineExceeded, nil, ErrServerShutdown, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, disconnect := context.WithCancel(context.Background())
			defer disconnect()
			switch tc.client {
			case "cancelled":
				disconnect()
			case "expired":
				var stop context.CancelFunc
				ctx, stop = context.WithTimeout(ctx, 0)
				defer stop()
			}

			shutdown, stopServer := context.WithCancel(context.Background())
			defer stopServer()
			if tc.shutdown == "started" {
				stopServer()
			}

			served := false
			serveSawErr := error(nil)
			serve := func(sctx context.Context) error {
				served = true
				serveSawErr = sctx.Err()
				switch tc.mode {
				case "fail":
					return errProtocol
				case "shutdown-then-wait":
					stopServer()
					<-sctx.Done()
					return sctx.Err()
				case "disconnect-then-wait":
					disconnect()
					<-sctx.Done()
					return sctx.Err()
				}
				return nil
			}

			err := ServeSubscription(ctx, shutdown, serve)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ServeSubscription() error = %v, want %v", err, tc.wantErr)
			}
			if tc.wantWrapped != nil && !errors.Is(err, tc.wantWrapped) {
				t.Errorf("ServeSubscription() error = %v, want it to also wrap %v", err, tc.wantWrapped)
			}
			if tc.wantNoWrap != nil && errors.Is(err, tc.wantNoWrap) {
				t.Errorf("ServeSubscription() error = %v, want it NOT to wrap %v", err, tc.wantNoWrap)
			}
			if served != tc.wantServed {
				t.Fatalf("serve called = %v, want %v", served, tc.wantServed)
			}
			if served && serveSawErr != nil {
				t.Errorf("merged context Err() at entry = %v, want nil", serveSawErr)
			}
		})
	}
}
