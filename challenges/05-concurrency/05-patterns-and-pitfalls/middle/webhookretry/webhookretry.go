// Package webhookretry — Gopher Workplace challenge.
package webhookretry

import "context"

// Delivery records how many attempts one subscriber endpoint needed.
type Delivery struct {
	Endpoint string
	Attempts int
}

// DeliverAll pushes the event to every subscriber endpoint with at most limit
// deliveries in flight — a buffered channel is the semaphore — and retries a
// failing endpoint up to attempts times before giving up.
//
// The retry loop is cancellation aware: a finished context stops the loop
// between attempts instead of burning the remaining budget. The first endpoint
// that exhausts its attempts cancels the rest and its error is returned with a
// nil slice.
//
// Results come back in endpoint order. A limit or attempts below 1 is treated
// as 1.
//
// Examples:
//
//	DeliverAll(live ctx, ["ok-a" "flaky-2"], 2, 3, deliver) => [{ok-a 1} {flaky-2 3}]
//	DeliverAll(live ctx, ["dead-a"], 2, 3, deliver)         => errDeliver
//	DeliverAll(cancelled ctx, ["ok-a"], 2, 3, deliver)      => context.Canceled
func DeliverAll(ctx context.Context, endpoints []string, limit, attempts int, deliver func(context.Context, string) error) ([]Delivery, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
