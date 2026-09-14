# First Subscriber to Fail Cancels the Fan-Out

## Intuition

Two things have to happen when one member of a fan-out fails: everybody else needs to hear about it, and exactly one error needs to survive to the caller. Writing that by hand means a `WaitGroup`, a mutex around a "first error" variable, and a `context.WithCancel` you must remember to trigger from the failing goroutine. `errgroup.WithContext` is that exact bundle, already written and already tested.

The one thing the library cannot do for you is *deliver* the derived context to the work. `gctx` only matters if the workers actually receive it; a fan-out that passes the outer `ctx` down compiles, passes every happy-path test, and quietly never cancels anything.

## Approach

1. Guard: `if err := ctx.Err(); err != nil { return err }`.
2. `g, gctx := errgroup.WithContext(ctx)`.
3. For each endpoint, `g.Go` a closure that calls `deliver(gctx, endpoint)`.
4. `return g.Wait()`.

## Solution

```go
import (
	"context"

	"golang.org/x/sync/errgroup"
)

// Deliver POSTs one event to one subscriber endpoint.
type Deliver func(ctx context.Context, endpoint string) error

// DispatchEvent delivers a single event to every subscriber endpoint at once
// and reports whether the whole fan-out succeeded. The deliveries share one
// derived context, so the first endpoint that fails cancels the deliveries
// still in flight instead of letting them run against a fan-out that is already
// doomed.
//
// It returns nil when every endpoint accepted the event, the first error
// otherwise, and ctx.Err() when the request context was finished before any
// delivery started. An empty endpoint list is a no-op.
//
// Examples:
//
//	DispatchEvent(ctx, nil, deliver)                        => nil
//	DispatchEvent(ctx, ["a", "b"], deliver that accepts)    => nil
//	DispatchEvent(ctx, ["a", "bad"], deliver)               => the "bad" endpoint's error
func DispatchEvent(ctx context.Context, endpoints []string, deliver Deliver) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(endpoints) == 0 {
		return nil
	}

	g, gctx := errgroup.WithContext(ctx)
	for _, endpoint := range endpoints {
		g.Go(func() error {
			return deliver(gctx, endpoint)
		})
	}
	return g.Wait()
}
```

## Walkthrough

- **All accept.** Three goroutines run, each returns nil, `Wait` returns nil, and `gctx` is cancelled by `Wait` on the way out — which is why no `defer cancel()` is needed with an errgroup.
- **One rejects.** The bad endpoint returns `errRejected`; the group records it (first error only) and cancels `gctx`. The two blocked deliveries wake on `<-dctx.Done()` and return `context.Canceled`, which the group throws away. `Wait` reports `errRejected` regardless of which position the bad endpoint occupied in the slice.
- **Already-dead request.** The top guard returns before any goroutine exists, so `calls` stays at zero. Without it, `errgroup` would happily start three goroutines and three deliveries against a context that is already done.
- Since Go 1.22 the loop variable is per-iteration, so capturing `endpoint` directly in the closure is correct; on older versions this is the classic fan-out bug where every goroutine delivers to the last endpoint.

## Pitfalls

- Passing `ctx` to `deliver` instead of `gctx`: the group still collects the error, but nothing is ever cancelled, and the test's slow deliveries hit the `errStuck` guard.
- Calling `g.Wait()` inside the loop: that serialises the fan-out into a sequential walk.
- Wrapping `g.Wait()` in "if the error is `context.Canceled`, return nil" — that swallows a genuine client hang-up.
- Expecting `Wait` to return *all* the errors. It returns the first; use `errgroup` plus your own collected slice if you need every failure.
- Forgetting that `errgroup.WithContext`'s context is cancelled when `Wait` returns: keeping `gctx` alive past that point gives you a context that is already done.
