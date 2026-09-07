// Package cardhold — Gopher Workplace challenge.
package cardhold

import (
	"context"
	"time"
)

// Release settles or voids an authorisation hold at the card network.
type Release func(ctx context.Context) error

// CardHold is an open authorisation hold on a customer's card. It owns a
// context with its own time-to-live: if nobody settles the hold within the TTL
// the network call is abandoned, and closing the hold must free that timer at
// once rather than leaving it armed until the TTL runs out.
type CardHold struct {
	ctx     context.Context
	cancel  context.CancelFunc
	release Release
}

// OpenHold opens a hold that lives at most ttl, and no longer than the parent
// checkout context.
//
// Examples:
//
//	OpenHold(ctx, time.Minute, settle).Close() => nil, hold context finished
//	hold.Close() when settle fails            => errNetworkDown
//	cancelling the checkout                   => hold.Err() == context.Canceled
func OpenHold(parent context.Context, ttl time.Duration, release Release) *CardHold {
	ctx, cancel := context.WithTimeout(parent, ttl)
	return &CardHold{ctx: ctx, cancel: cancel, release: release}
}

// Done reports when the hold's context is finished.
func (h *CardHold) Done() <-chan struct{} { return h.ctx.Done() }

// Err reports why the hold's context finished, or nil while it is open.
func (h *CardHold) Err() error { return h.ctx.Err() }

// Close settles the hold and releases everything it owns. It is safe to call
// more than once.
func (h *CardHold) Close() error {
	var err error
	if h.release != nil {
		err = h.release(h.ctx)
		h.release = nil
	}
	// CHANGE CODE BELOW THIS LINE
	h.cancel = nil
	// CHANGE CODE ABOVE THIS LINE
	return err
}
