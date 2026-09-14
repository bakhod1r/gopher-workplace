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
			// CHANGE CODE BELOW THIS LINE
			return last, nil
			// CHANGE CODE ABOVE THIS LINE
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
