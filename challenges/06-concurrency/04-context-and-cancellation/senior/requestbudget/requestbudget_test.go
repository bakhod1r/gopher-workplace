package requestbudget

import (
	"context"
	"errors"
	"testing"
	"time"
)

var (
	errWarehouseDown = errors.New("warehouse unavailable")
	errNoPropagation = errors.New("query context outlived the request")
)

// waitLimit bounds every wait in this test: a wait that runs out is a failure
// report, never a source of timing flakiness.
const waitLimit = 2 * time.Second

func liveRequest() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

func hungUpRequest() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx, cancel
}

func expiredRequest() (context.Context, context.CancelFunc) {
	return context.WithDeadline(context.Background(), time.Unix(0, 0))
}

// answering returns the row straight away.
func answering(row string) func(context.CancelFunc, *int, *bool) Query {
	return func(_ context.CancelFunc, calls *int, sawDeadline *bool) Query {
		return func(ctx context.Context) (string, error) {
			*calls++
			_, *sawDeadline = ctx.Deadline()
			return row, nil
		}
	}
}

// failing models the warehouse rejecting the query.
func failing(_ context.CancelFunc, calls *int, sawDeadline *bool) Query {
	return func(ctx context.Context) (string, error) {
		*calls++
		_, *sawDeadline = ctx.Deadline()
		return "", errWarehouseDown
	}
}

// disconnecting models the browser closing the tab while the query runs: the
// request context is cancelled and the query waits for that to reach it.
func disconnecting(hangUp context.CancelFunc, calls *int, sawDeadline *bool) Query {
	return func(ctx context.Context) (string, error) {
		*calls++
		_, *sawDeadline = ctx.Deadline()
		hangUp()
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(waitLimit):
			return "", errNoPropagation
		}
	}
}

func TestServeReport(t *testing.T) {
	cases := []struct {
		name      string
		request   func() (context.Context, context.CancelFunc)
		query     func(context.CancelFunc, *int, *bool) Query
		want      string
		wantErr   error
		wantCalls int
	}{
		{"row_returned", liveRequest, answering("revenue-eu"), "revenue-eu", nil, 1},
		{"warehouse_error", liveRequest, failing, "", errWarehouseDown, 1},
		{"client_hung_up_before_query", hungUpRequest, answering("revenue-eu"), "", context.Canceled, 0},
		{"request_budget_already_spent", expiredRequest, answering("revenue-eu"), "", context.DeadlineExceeded, 0},
		{"client_hangs_up_mid_query", liveRequest, disconnecting, "", context.Canceled, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := tc.request()
			defer cancel()

			calls, sawDeadline := 0, false
			got, err := ServeReport(ctx, time.Minute, tc.query(cancel, &calls, &sawDeadline))

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ServeReport() error = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("ServeReport() row = %q, want %q", got, tc.want)
			}
			if calls != tc.wantCalls {
				t.Errorf("query called %d times, want %d", calls, tc.wantCalls)
			}
			if calls > 0 && !sawDeadline {
				t.Error("query context carried no deadline, want the request budget applied")
			}
		})
	}
}
