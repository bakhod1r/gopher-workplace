package apiproxy

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

var errBadGateway = errors.New("backend returned garbage")

func answers(body string) CallBackend {
	return func(ctx context.Context) (string, error) { return body, nil }
}

// reportsContext models a well-behaved client returning its context error.
func reportsContext(ctx context.Context) (string, error) { return "", ctx.Err() }

func garbage(_ context.Context) (string, error) { return "", errBadGateway }

// wrapsDeadline models a client that annotates the timeout on the way out.
func wrapsDeadline(_ context.Context) (string, error) {
	return "", fmt.Errorf("read response: %w", context.DeadlineExceeded)
}

func wrapsCancel(_ context.Context) (string, error) {
	return "", fmt.Errorf("write request: %w", context.Canceled)
}

func liveRequest() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

func clientGone() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx, cancel
}

func backendTooSlow() (context.Context, context.CancelFunc) {
	return context.WithDeadline(context.Background(), time.Unix(0, 0))
}

func TestProxy(t *testing.T) {
	cases := []struct {
		name      string
		request   func() (context.Context, context.CancelFunc)
		call      CallBackend
		wantBody  string
		wantClass error
		wantCause error
	}{
		{"backend_answers", liveRequest, answers("pong"), "pong", nil, nil},
		{"backend_garbage", liveRequest, garbage, "", ErrBackendFailed, errBadGateway},
		{"client_went_away", clientGone, reportsContext, "", ErrClientGone, context.Canceled},
		{"backend_blew_its_deadline", backendTooSlow, reportsContext, "", ErrBackendTimeout, context.DeadlineExceeded},
		{"wrapped_deadline", liveRequest, wrapsDeadline, "", ErrBackendTimeout, context.DeadlineExceeded},
		{"wrapped_cancel", liveRequest, wrapsCancel, "", ErrClientGone, context.Canceled},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := tc.request()
			defer cancel()

			body, err := Proxy(ctx, tc.call)

			if body != tc.wantBody {
				t.Errorf("Proxy() body = %q, want %q", body, tc.wantBody)
			}
			if tc.wantClass == nil {
				if err != nil {
					t.Fatalf("Proxy() error = %v, want nil", err)
				}
				return
			}
			if !errors.Is(err, tc.wantClass) {
				t.Fatalf("Proxy() error = %v, want class %v", err, tc.wantClass)
			}
			if !errors.Is(err, tc.wantCause) {
				t.Errorf("Proxy() error = %v, want it to wrap %v", err, tc.wantCause)
			}
			for _, other := range []error{ErrClientGone, ErrBackendTimeout, ErrBackendFailed} {
				if other != tc.wantClass && errors.Is(err, other) {
					t.Errorf("Proxy() error = %v is also classified as %v, want only %v", err, other, tc.wantClass)
				}
			}
		})
	}
}
