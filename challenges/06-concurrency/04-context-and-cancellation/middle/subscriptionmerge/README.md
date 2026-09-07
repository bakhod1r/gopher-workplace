# Merge Two Cancellation Sources into One Context

**Level:** middle
**Topic:** 06-concurrency → 04-context-and-cancellation

## Context

A websocket subscription has two owners. The client's connection context ends when the browser goes away; the process's shutdown context ends when the orchestrator sends `SIGTERM`. Neither is the parent of the other, and the subscription must end when *either* fires. Go has no `context.Merge`, so you build one: derive from the client context, and use `context.AfterFunc` to forward the shutdown into it. Doing it with `WithCancelCause` means the operator still learns which of the two reasons it was — "the process is going down" and "the user closed a tab" call for very different dashboards.

## Task

Implement the exported function(s) in [subscriptionmerge.go](subscriptionmerge.go) so that:

1. Return `ctx.Err()` if the client context is already finished, and an error wrapping both `ErrServerShutdown` and `shutdown.Err()` if the shutdown has already begun — in both cases without serving.
2. Derive `merged, cancel := context.WithCancelCause(ctx)` with `defer cancel(nil)`.
3. Forward the shutdown with `context.AfterFunc(shutdown, ...)`, whose callback cancels `merged` with an error wrapping `ErrServerShutdown` and `context.Cause(shutdown)`. Disarm it with `defer stop()`.
4. Call `serve(merged)`.
5. If `merged` ended, return `context.Cause(merged)`; otherwise return whatever `serve` returned.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  ServeSubscription(live ctx, live shutdown, serve returning nil)
Output: nil
```

**Example 2:**

```
Input:  ServeSubscription(live ctx, shutdown that fires while serving, serve)
Output: error wrapping ErrServerShutdown and context.Canceled
```

**Example 3:**

```
Input:  ServeSubscription(live ctx whose client disconnects while serving, live shutdown, serve)
Output: context.Canceled   (and NOT ErrServerShutdown)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Merging contexts** | The standard library has no merge: you derive from one and forward the other with `AfterFunc`. |
| 2 | **`AfterFunc` + `stop()`** | Without `stop`, the callback stays registered on the long-lived shutdown context for every connection ever served — a leak that grows with uptime. |
| 3 | **Cause tells the sources apart** | `merged.Err()` is `context.Canceled` for both reasons; only `context.Cause` distinguishes them. |

## Hint

Derive from the client context so its values still reach `serve`, and let the shutdown reach the subscription through the callback.

## Validate

```bash
make verify
```
