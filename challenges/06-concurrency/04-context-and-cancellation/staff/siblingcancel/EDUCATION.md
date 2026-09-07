# Sibling Cancel

## Intuition

Cancellation is a capability you get by *creating* a context, not by receiving one. Passing the caller's `ctx` straight through to the workers means `RunAll` has no way to stop them: it can observe the first error, record it, and then wait for 31 shards to finish work whose result has already been discarded.

Deriving `runCtx, cancel := context.WithCancel(ctx)` gives the function its own lever while keeping the caller's cancellation in the chain — both bounds apply. Calling `cancel` from the branch that records the first error means it fires exactly once, on the transition that decides the operation's outcome.

`defer cancel()` is not optional bookkeeping: without it the derived context stays registered on the parent for as long as the parent lives, which in a long-lived request context is a real leak.

## Approach

1. Derive a cancellable context from the caller's.
2. `defer cancel()` so it is always released.
3. Make `stop` that cancel, so the first recorded error ends the siblings.

## Solution

```go
// runCtx bounds the shard workers; stop is called once, by the shard that
// records the first error.
runCtx, cancel := context.WithCancel(ctx)
defer cancel()
stop := cancel
```

## Walkthrough

- The success and error-reporting tests pass with the bug: the return value was never wrong, only the resource behaviour.
- `TestFirstFailureStopsTheSiblings` is the discriminator — 31 shards wait on `ctx.Done()`, so with the bug `RunAll` never returns and the bounded helper reports it.
- The same test counts how many siblings actually observed the cancellation, so a fix that returns early while leaving the workers running still fails.
- `TestCallerCancellationStillReachesTheShards` keeps the parent in the chain, ruling out deriving from `context.Background()`.
- `stop()` is called inside the mutex, in the same branch that sets `first`, so it runs exactly once even when several shards fail together.

## Pitfalls

- Passing the parent context to workers you may need to stop — the defect here.
- Cancelling on *every* error rather than the first: harmless here, and it hides which failure was the cause.
- Returning as soon as the first error arrives without waiting for the workers: the caller regains control while goroutines still run — cancel *and* `wg.Wait()`.
- Omitting `defer cancel()`: the derived context stays attached to a possibly long-lived parent.
