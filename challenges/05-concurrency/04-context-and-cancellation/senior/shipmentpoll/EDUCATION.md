# A Poll That Stopped Without Saying Why

## Intuition

A polling loop has two honest endings — the thing finished, or we stopped waiting — and they must not share a return value. Returning a nil error from the cancellation arm makes "we ran out of time at `out_for_delivery`" indistinguishable from delivery, so the retry that should have happened never does.

## Approach

1. Keep the last status seen in a variable across iterations.
2. In the `ctx.Done()` arm, return that status together with `ctx.Err()`.
3. Return `nil` only when the carrier itself reports `"delivered"`.
4. Pass the carrier's own errors straight through.

## Solution

```go
// Package shipmentpoll — Gopher Workplace challenge.
package shipmentpoll

import (
	"context"
	"errors"
)

// CheckStatus asks the carrier for the current status of the shipment.
type CheckStatus func(ctx context.Context) (string, error)

// ErrPollingStopped reports that the poll ticker was shut down before the
// shipment reached a final state.
var ErrPollingStopped = errors.New("polling stopped")

// PollShipment polls the carrier until the shipment is delivered, returning the
// last status it saw and why it stopped. The caller retries whatever did not
// reach "delivered", so a poll abandoned by its context must not come back
// looking like a completed one.
//
// Examples:
//
//	PollShipment(ctx, ticks, carrier reporting delivered) => "delivered", nil
//	PollShipment(ctx, ticks, carrier stuck in transit)    => "in_transit", context.Canceled
//	PollShipment(ctx, closed ticks, carrier)              => "unknown", ErrPollingStopped
func PollShipment(ctx context.Context, ticks <-chan struct{}, check CheckStatus) (string, error) {
	last := "unknown"

	for {
		select {
		case <-ctx.Done():
			return last, ctx.Err()
		case _, open := <-ticks:
			if !open {
				return last, ErrPollingStopped
			}
			status, err := check(ctx)
			if err != nil {
				return last, err
			}
			last = status
			if status == "delivered" {
				return status, nil
			}
		}
	}
}
```

## Walkthrough

- `poll_abandoned_mid_flight` supplies two ticks; the carrier answers `in_transit`, then `out_for_delivery` and abandons the poll.
- The loop comes round with no ticks left and `ctx.Done()` closed.
- The defect returns `"out_for_delivery", nil`, and the caller treats the shipment as settled.
- Returning `ctx.Err()` gives `"out_for_delivery", context.Canceled`, and the shipment goes back on the queue.

## Pitfalls

- The defect: the `ctx.Done()` arm returns a nil error, so an abandoned poll looks finished. Fix: return `ctx.Err()`.
- Returning `"unknown"` on cancellation and losing the last status the caller could have used.
- Collapsing `ErrPollingStopped` and `ctx.Err()` into one error — a shut-down ticker and an abandoned caller need different handling.
- Polling without ever selecting on `ctx.Done()`, which is the same bug one step earlier.
