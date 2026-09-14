# Watch Registry

**Level:** staff
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

Subscription handlers register a callback that runs when the subscriber's context is cancelled. The registry object lives for the lifetime of the process, and so does the parent context it hangs those callbacks on — while the subscriptions themselves last seconds.

The code in [watchregistry.go](watchregistry.go) compiles, fires callbacks exactly when it should, and passes every functional test. In production the process grows a few hundred bytes per subscription, forever, and one cancellation eventually wakes millions of dead callbacks. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Unwatch` so that:

1. After `Unwatch`, the callback never runs — not even when the context is cancelled later.
2. The registration is taken back off the subscriber's context, not merely forgotten by the registry.
3. After 100_000 watch/unwatch cycles on one long-lived parent, cancelling that parent fires **zero** callbacks and leaves the goroutine count bounded.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
r.Watch(ctx, "sub-1", fn); cancel()                     => fn runs
```

**Example 2:**

```
r.Watch(ctx, "sub-1", fn); r.Unwatch("sub-1"); cancel() => fn does not run
```

**Example 3:**

```
100_000 watch/unwatch cycles, then cancel the parent    => Fired() == 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`context.AfterFunc` returns a `stop`** | The return value is not decorative: it is the only way to detach the registration. |
| 2 | **Registrations live on the parent** | The parent holds the callback, so a long-lived parent accumulates every one you never stopped. |
| 3 | **Forgetting ≠ unregistering** | Deleting your own map entry frees your bookkeeping and nothing on the context. |
| 4 | **Scale changes the symptom** | One stale registration is invisible; 100_000 of them is a memory leak and a thundering callback storm. |

## Hint

`stop()` reports whether it prevented the callback from running. The buggy version never asks.

## Validate

```bash
make verify
go test -race ./...
```
