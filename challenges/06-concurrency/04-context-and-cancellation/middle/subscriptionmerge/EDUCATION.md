# Merge Two Cancellation Sources into One Context

## Intuition

Contexts form a tree, and a tree node has exactly one parent — so "end when either of these two unrelated contexts ends" has no direct expression in the API. The idiom is to pick one as the parent (the one whose *values* you want, which here is the client's) and to bridge the other in with `context.AfterFunc`, which is precisely a "run this when that context ends" hook.

The moment you have two reasons, you also want to know which one happened, and `Err()` cannot tell you: it says `context.Canceled` either way. `WithCancelCause` is what makes the merged context carry that extra bit, so the shutdown path can be reported as a shutdown all the way down the stack.

## Approach

1. Guard both inputs: `ctx.Err()` returns as-is; `shutdown.Err()` becomes an `ErrServerShutdown` wrap.
2. `merged, cancel := context.WithCancelCause(ctx)`; `defer cancel(nil)`.
3. `stop := context.AfterFunc(shutdown, func() { cancel(fmt.Errorf("%w: %w", ErrServerShutdown, context.Cause(shutdown))) })`; `defer stop()`.
4. `err := serve(merged)`.
5. `if merged.Err() != nil { return context.Cause(merged) }`; otherwise return `err`.

## Solution

```go
import (
	"context"
	"errors"
	"fmt"
)

// ErrServerShutdown reports that the subscription ended because the process is
// going away, not because the client disconnected.
var ErrServerShutdown = errors.New("server shutting down")

// Serve pumps the websocket subscription until its context ends.
type Serve func(ctx context.Context) error

// ServeSubscription runs one websocket subscription that has two independent
// reasons to end: the client's connection context, and the process-wide
// shutdown context. Neither is the parent of the other, so the subscription
// needs a context that ends when *either* does — and it must be able to tell
// the operator which one it was.
//
// The merged context is cancelled with a cause, so a shutdown is reported as an
// error wrapping ErrServerShutdown while a client hang-up stays plain
// context.Canceled. If the shutdown has already begun the subscription is
// refused outright.
//
// Examples:
//
//	ServeSubscription(ctx, live shutdown ctx, serve) => whatever serve returns
//	ServeSubscription(ctx, shutdown ctx that fires, serve) => error wrapping ErrServerShutdown
//	ServeSubscription(cancelled ctx, live shutdown ctx, serve) => context.Canceled
func ServeSubscription(ctx, shutdown context.Context, serve Serve) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := shutdown.Err(); err != nil {
		return fmt.Errorf("%w: %w", ErrServerShutdown, err)
	}

	merged, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	stop := context.AfterFunc(shutdown, func() {
		cancel(fmt.Errorf("%w: %w", ErrServerShutdown, context.Cause(shutdown)))
	})
	defer stop()

	err := serve(merged)

	if merged.Err() != nil {
		return context.Cause(merged)
	}
	return err
}
```

## Walkthrough

- **Normal end.** `serve` returns nil, `merged` is untouched, and both defers unwind: the hook is disarmed and the context released. Disarming matters — the shutdown context lives as long as the process, and every subscription that forgets `stop()` leaves a closure attached to it forever.
- **Shutdown mid-stream.** The callback fires on the shutdown's own goroutine and cancels `merged` with the wrapped cause. `serve`, parked on `<-sctx.Done()`, wakes and returns `context.Canceled` — which is discarded, because `merged.Err()` is non-nil and `context.Cause` has the better answer: an error satisfying `errors.Is(err, ErrServerShutdown)`.
- **Client disconnects mid-stream.** The parent ends, `merged` inherits that, and since no cause was ever set on the child, `context.Cause` walks up and reports the parent's `context.Canceled`. The test also asserts the result does *not* wrap `ErrServerShutdown` — reporting a client hang-up as a shutdown would make every deploy dashboard lie.
- **Shutdown already started.** Refused before serving. Accepting a new subscription onto a process that is draining is how a rolling deploy ends up with connections it cannot close.
- **Client already gone.** Same shape, and note the order: the client guard comes first, so an expired connection budget reports `context.DeadlineExceeded` rather than a shutdown.

## Pitfalls

- Spawning a goroutine that does `select { case <-shutdown.Done(): cancel(...) }` instead of using `AfterFunc`: it works, but the goroutine lives until *one of the two* contexts ends, so on a live shutdown context it survives the subscription — a leak per connection. `AfterFunc` plus `stop()` has no goroutine at all until the context fires.
- Forgetting `stop()`, which leaks a registration on a process-lifetime context.
- Deriving `merged` from `shutdown` instead of `ctx`: the client's values and deadline vanish from the subscription.
- Returning `serve`'s error unconditionally — you get `context.Canceled` and lose the cause you built.
- Returning `merged.Err()` instead of `context.Cause(merged)`: same loss, one line earlier.
- Using `cancel(nil)` in the `AfterFunc` callback: that cancels without a cause, and the shutdown becomes indistinguishable from a hang-up.
