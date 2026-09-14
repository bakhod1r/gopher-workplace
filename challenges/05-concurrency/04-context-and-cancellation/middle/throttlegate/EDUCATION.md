# A Cancellable Wait at the Admission Gate

## Intuition

Queue time is real latency, and it is the part of a request's life that is easiest to forget to bound. A goroutine blocked on `<-slots` is waiting for an event that may be minutes away, on behalf of a client that may already be gone. Making the acquire a `select` against `ctx.Done()` turns unbounded queueing into "wait as long as this request has left", which is the only sensible policy.

The second idea is ownership. Between the successful receive and the eventual send, this call *owns* a permit, and a permit that is never returned is capacity permanently lost. `defer` is what makes ownership survive every exit — the ordinary return, the failed query, and a panic in the query.

## Approach

1. `if err := ctx.Err(); err != nil { return "", err }`.
2. `select { case <-slots: case <-ctx.Done(): return "", ctx.Err() }`.
3. `defer func() { slots <- struct{}{} }()` immediately after acquiring.
4. `return query(ctx)`.

## Solution

```go
import (
	"context"
)

// Query runs the expensive analytics query once a slot has been acquired.
type Query func(ctx context.Context) (string, error)

// RunThrottled admits a request to the analytics backend only when a
// concurrency slot is free. The slots channel is the semaphore: a value in it
// is a permit, taking one is acquiring, putting it back is releasing.
//
// Waiting for a permit is the part that must stay cancellable. A request whose
// client has already left must not sit in the admission queue, and it certainly
// must not take a permit it is about to waste — so the wait watches ctx.Done()
// alongside the semaphore, and a request that arrives already finished never
// queues at all.
//
// The permit is returned on every path once acquired, including when the query
// fails.
//
// Examples:
//
//	RunThrottled(ctx, slots with a free permit, query) => the query's result
//	RunThrottled(ctx, saturated slots, query)          => "", context.Canceled once the client leaves
//	RunThrottled(cancelled ctx, free slots, query)     => "", context.Canceled (no permit taken)
func RunThrottled(ctx context.Context, slots chan struct{}, query Query) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	select {
	case <-slots:
	case <-ctx.Done():
		return "", ctx.Err()
	}
	defer func() { slots <- struct{}{} }()

	return query(ctx)
}
```

## Walkthrough

- **Permit available.** One permit is taken, the query observes exactly `free-1` permits left — the test checks that from *inside* the query, which is the only place the "held" state is observable — and the deferred send restores the count before the function returns.
- **Failed query.** Same release. This is the leak that kills throttled services in production: the error path forgets the send, and after a few hundred failures the pool has no permits left and every request hangs at the gate forever.
- **Saturated and the client is gone.** With no permits and a dead context, the guard returns `context.Canceled` — or `context.DeadlineExceeded` for an expired budget — without queueing.
- **Client gone but permits free.** Both the receive and `<-ctx.Done()` would be ready, and `select` picks uniformly at random among ready arms, so without the guard this case would pass roughly half the time. With it, no permit is taken and the count afterwards is still 2. The scarce resource stays available to a request that can actually use it.
- The release is a send into a buffered channel with guaranteed room — this call is holding one of the slots — so it can never block.

## Pitfalls

- `<-slots` on its own: an uncancellable, unbounded wait, and the admission queue becomes an invisible source of latency nobody can bound.
- Releasing with a plain statement at the end instead of `defer`: the error return path skips it and capacity leaks.
- Deferring the release *before* the acquire succeeds — you then return a permit you never took, and the semaphore's capacity silently grows.
- Skipping the pre-select guard and then writing a test that asserts the permit count: it passes half the time, which is the worst kind of test.
- Using a `sync.Mutex` or a counter for this. Neither can be waited on with a context; the channel can.
