// Package queuedrain — Gopher Workplace challenge.
package queuedrain

import "context"

// Handle processes one message from the partition.
type Handle func(ctx context.Context, msg string) error

// DrainBatch works through one fetched batch of queue messages. The supervisor
// commits the offset for the messages this call reports as done, so the second
// return value is not decoration: a nil error means "the batch finished", and a
// rebalance interrupting the drain must never look like that.
//
// Examples:
//
//	DrainBatch(ctx, 5 msgs, ok handler)              => 5, nil
//	DrainBatch(revoked ctx, 5 msgs, ok handler)      => 0, context.Canceled
//	DrainBatch(ctx, 5 msgs, rebalance during msg-2)  => 3, context.Canceled
func DrainBatch(ctx context.Context, msgs []string, handle Handle) (int, error) {
	done := 0
	for _, msg := range msgs {
		select {
		case <-ctx.Done():
			// CHANGE CODE BELOW THIS LINE
			return done, nil
			// CHANGE CODE ABOVE THIS LINE
		default:
		}
		if err := handle(ctx, msg); err != nil {
			return done, err
		}
		done++
	}
	return done, nil
}
