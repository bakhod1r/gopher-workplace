# The Metric for the Request That Died

## Intuition

Post-hoc work — metrics, audit rows, cleanup — is triggered by the request ending, so it cannot inherit the request's cancellation without cancelling itself. `context.WithoutCancel` keeps the values that make the metric useful while cutting the signal that would kill it, and a fresh timeout keeps it bounded.

## Approach

1. Run the handler on the caller's context, unchanged.
2. Derive the metric context from `context.WithoutCancel(ctx)` so the labels survive but the cancellation does not.
3. Wrap it in `context.WithTimeout(..., budget)` and `defer cancel()`.
4. Record the handler's outcome and return the handler's own body and error.

## Solution

```go
// Package metricflush — Gopher Workplace challenge.
package metricflush

import (
	"context"
	"time"
)

// Handle serves the request and returns the response body.
type Handle func(ctx context.Context) (string, error)

// Record writes the request outcome to the metrics backend.
type Record func(ctx context.Context, outcome error) error

// ServeWithMetrics runs a handler and then records how it went. The interesting
// requests are exactly the ones whose context died — a client hang-up or a blown
// deadline — so the metric write cannot run on that context. It gets its own
// short budget instead, while keeping the request's values for the labels.
//
// Examples:
//
//	ServeWithMetrics(ctx, time.Second, ok handler, recorder)      => body, nil
//	ServeWithMetrics(ctx, time.Second, handler, hang-up mid-work) => "", context.Canceled (metric still written)
//	ServeWithMetrics(ctx, 0, ok handler, recorder honouring ctx)  => "", context.DeadlineExceeded
func ServeWithMetrics(ctx context.Context, budget time.Duration, handle Handle, record Record) (string, error) {
	body, err := handle(ctx)

	metricCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), budget)
	defer cancel()

	if rerr := record(metricCtx, err); rerr != nil {
		return "", rerr
	}
	return body, err
}
```

## Walkthrough

- `client_hung_up_mid_request` cancels the request from inside the handler, which returns `context.Canceled`.
- With the defect, `metricCtx` inherits that cancellation: the recorder sees a finished context and refuses the write, so `ServeWithMetrics` returns `errMetricDropped` and the failure is invisible on the dashboard.
- With `WithoutCancel`, the recorder gets a live context carrying `GET /orders` and a one-minute budget, writes the metric with `context.Canceled` as the outcome, and the handler's error is returned to the caller.
- `request_deadline_blown` is the same story for an expired deadline.

## Pitfalls

- The defect: the metric context inherits the request's cancellation, so failed requests drop their own telemetry. Fix: derive it from `context.WithoutCancel(ctx)`.
- `context.Background()` instead — the write survives, but every label is gone.
- Detaching without a timeout, so a slow metrics backend blocks the handler indefinitely.
- Returning the recorder's error in place of the handler's, hiding what actually happened to the request.
