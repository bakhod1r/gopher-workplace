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

	// CHANGE CODE BELOW THIS LINE
	metricCtx, cancel := context.WithTimeout(ctx, budget)
	// CHANGE CODE ABOVE THIS LINE
	defer cancel()

	if rerr := record(metricCtx, err); rerr != nil {
		return "", rerr
	}
	return body, err
}
