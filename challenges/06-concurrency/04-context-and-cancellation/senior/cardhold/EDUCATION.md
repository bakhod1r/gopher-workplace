# Closing an Authorisation Hold

## Intuition

`context.WithTimeout` hands back a cancel func that is not optional bookkeeping: it removes the child from the parent's watcher list and stops the runtime timer. Until it is called, the context, its timer, and everything they close over stay alive for the whole TTL — invisible until a busy day multiplies it by a million.

## Approach

1. Settle first, while the context is still live, so the network call is not cancelled out from under itself.
2. Guard the settle call so repeated `Close` calls only settle once.
3. Then call `h.cancel()` — invoke it, do not merely forget it.
4. `cancel` is idempotent, so a second `Close` calling it again is harmless.

## Solution

```go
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
	h.cancel()
	return err
}
```

## Walkthrough

- `settled` opens a hold under an hour-long TTL and closes it immediately.
- The release func records `ctx.Err()`; it must be nil, proving the teardown happens after the settle, not before.
- The test then waits on `hold.Done()`. With `h.cancel = nil` nothing ever closes that channel, the bounded wait runs out and the test reports the leak.
- With `h.cancel()`, `Done()` is closed before the wait even starts and `Err()` is `context.Canceled`.

## Pitfalls

- The defect: `h.cancel = nil` drops the cancel func instead of calling it, leaking the context and its timer. Fix: `h.cancel()`.
- Cancelling *before* the settle call — the network request is then aborted by your own teardown.
- Assuming an expiring timeout cleans up for you: it does, eventually, which is what makes the leak so slow to notice.
- Guarding `cancel()` behind a `sync.Once` for safety — it is already safe to call twice.
