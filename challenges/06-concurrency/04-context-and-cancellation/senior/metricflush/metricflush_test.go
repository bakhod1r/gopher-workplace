package metricflush

import (
	"context"
	"errors"
	"testing"
	"time"
)

var (
	errHandlerFailed = errors.New("handler failed")
	errMetricDropped = errors.New("metric dropped: context already finished")
)

type routeKey struct{}

// recorder refuses to write when its context is already finished — the way a
// metrics client behaves — and records what it observed.
type recorder struct {
	calls   int
	route   string
	seenErr error
	hasTTL  bool
}

func (r *recorder) record(ctx context.Context, outcome error) error {
	r.calls++
	r.seenErr = outcome
	_, r.hasTTL = ctx.Deadline()
	if route, ok := ctx.Value(routeKey{}).(string); ok {
		r.route = route
	}
	if err := ctx.Err(); err != nil {
		return errMetricDropped
	}
	return nil
}

func requestCtx(state string) (context.Context, context.CancelFunc) {
	ctx := context.WithValue(context.Background(), routeKey{}, "GET /orders")
	switch state {
	case "expired":
		return context.WithDeadline(ctx, time.Unix(0, 0))
	case "cancelled":
		ctx, cancel := context.WithCancel(ctx)
		cancel()
		return ctx, cancel
	default:
		return context.WithCancel(ctx)
	}
}

func serving(body string, err error) Handle {
	return func(ctx context.Context) (string, error) { return body, err }
}

// hangingUp models the client closing the connection while the handler runs.
func hangingUp(hangUp context.CancelFunc) Handle {
	return func(ctx context.Context) (string, error) {
		hangUp()
		return "", ctx.Err()
	}
}

func TestServeWithMetrics(t *testing.T) {
	cases := []struct {
		name        string
		state       string
		hangingUp   bool
		handlerErr  error
		wantBody    string
		wantErr     error
		wantOutcome error
	}{
		{"request_served", "live", false, nil, "orders", nil, nil},
		{"handler_failed", "live", false, errHandlerFailed, "orders", errHandlerFailed, errHandlerFailed},
		{"client_hung_up_mid_request", "live", true, nil, "", context.Canceled, context.Canceled},
		{"request_already_cancelled", "cancelled", false, nil, "orders", nil, nil},
		{"request_deadline_blown", "expired", false, nil, "orders", nil, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := requestCtx(tc.state)
			defer cancel()

			handle := serving("orders", tc.handlerErr)
			if tc.hangingUp {
				handle = hangingUp(cancel)
			}
			rec := &recorder{}

			body, err := ServeWithMetrics(ctx, time.Minute, handle, rec.record)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ServeWithMetrics() error = %v, want %v", err, tc.wantErr)
			}
			if body != tc.wantBody {
				t.Errorf("ServeWithMetrics() body = %q, want %q", body, tc.wantBody)
			}
			if rec.calls != 1 {
				t.Fatalf("metrics written %d times, want 1", rec.calls)
			}
			if !errors.Is(rec.seenErr, tc.wantOutcome) {
				t.Errorf("metric outcome = %v, want %v", rec.seenErr, tc.wantOutcome)
			}
			if !rec.hasTTL {
				t.Error("metric context carried no deadline, want the write budget applied")
			}
			if rec.route != "GET /orders" {
				t.Errorf("metric context lost its labels: route = %q, want %q", rec.route, "GET /orders")
			}
		})
	}
}
