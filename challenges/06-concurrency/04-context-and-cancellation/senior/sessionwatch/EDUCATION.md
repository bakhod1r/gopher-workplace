# A Watcher That Survived Logout

## Intuition

Cancelling a context does not stop a goroutine — it closes a channel and hopes someone is listening. A receive on the tick channel is an unconditional block: after logout no tick will ever arrive, so the watcher parks there forever, holding the session, the provider client, and everything they reference.

## Approach

1. Wrap the body in a `select` over `ctx.Done()` and the tick channel.
2. On `Done`, send `ctx.Err()` and return so the deferred `close` runs.
3. On a tick, revalidate; on a rejection, send the error and return.
4. A closed tick channel ends the loop with no error at all.

## Solution

```go
// Package sessionwatch — Gopher Workplace challenge.
package sessionwatch

import "context"

// Revalidate asks the identity provider whether the session is still valid.
type Revalidate func(ctx context.Context) error

// WatchSession revalidates a logged-in session on every tick until either the
// provider rejects it, the ticks stop, or the session context ends. The
// returned channel carries the reason the watcher stopped and is closed when
// the goroutine is gone: a watcher that survives its own cancelled context
// keeps a session — and its credentials — alive after logout.
//
// Examples:
//
//	WatchSession(ctx, ticks, ok provider); close(ticks) => channel closes, no error
//	WatchSession(ctx, ticks, provider rejecting)        => errSessionRevoked
//	WatchSession(ctx, ticks, ok provider); cancel(ctx)  => context.Canceled
func WatchSession(ctx context.Context, ticks <-chan struct{}, check Revalidate) <-chan error {
	stopped := make(chan error, 1)

	go func() {
		defer close(stopped)
		for {
			select {
			case <-ctx.Done():
				stopped <- ctx.Err()
				return
			case _, open := <-ticks:
				if !open {
					return
				}
				if err := check(ctx); err != nil {
					stopped <- err
					return
				}
			}
		}
	}()

	return stopped
}
```

## Walkthrough

- `logout_after_some_ticks` delivers two ticks, both revalidated, then cancels the session.
- With the defect the goroutine is parked on `<-ticks` and never notices; the bounded wait runs out and the test reports the leaked watcher.
- With the `select`, `ctx.Done()` wins immediately, `context.Canceled` arrives on the channel, and the deferred `close` proves the goroutine returned.
- `ticks_stop` still ends silently: the receive reports the channel closed, and the loop returns without sending anything.

## Pitfalls

- The defect: an unconditional `<-ticks` receive, so cancellation can never wake the watcher. Fix: `select` on `ctx.Done()` and the tick channel.
- Sending on an unbuffered result channel with nobody receiving — a different way to leak the same goroutine.
- Checking `ctx.Err()` *after* the receive: it only runs once a tick arrives, which is exactly what stops happening.
- Forgetting `defer close(stopped)`, leaving callers unable to tell a stopped watcher from a slow one.
