# Closing an Authorisation Hold

**Level:** senior
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

Checkout opens an authorisation hold on the customer's card, with a one-minute TTL enforced by a context timer. Under Black Friday load the service accumulates millions of live timers and its memory climbs all shift, even though every hold is settled within a second.

The code in [cardhold.go](cardhold.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `(*CardHold).Close` so that:

1. `Close` settles the hold exactly once, no matter how often it is called.
2. The settle call sees a still-live context — `ctx.Err()` is nil while the network call runs.
3. After `Close` returns, the hold's context is finished and `Err()` reports `context.Canceled`.
4. Cancelling the checkout context still finishes the hold.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  OpenHold(ctx, time.Minute, settle); hold.Close()
Output: nil, hold.Err() == context.Canceled
```

**Example 2:**

```
Input:  hold.Close() when the network call fails
Output: errNetworkDown, hold.Err() == context.Canceled
```

_Explanation:_ the settle error is returned, the hold is still torn down.

**Example 3:**

```
Input:  cancel the checkout context, then hold.Err()
Output: context.Canceled
```

_Explanation:_ cancellation reaches the hold from the parent too.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Cancel funcs must be called** | A stored `context.CancelFunc` is only useful if something eventually invokes it. |
| 2 | **Timer lifetime** | A `WithTimeout` context keeps a runtime timer and a parent registration alive until cancelled or fired. |
| 3 | **Idempotent teardown** | `cancel()` is safe to call repeatedly; guarding the *release* call is what makes `Close` idempotent. |

## Hint

`Close` does drop its reference to the cancel func. Dropping a reference is not the same as calling it.

## Validate

```bash
make verify
go test -race ./...
```
