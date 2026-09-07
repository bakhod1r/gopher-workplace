# Keep the Cache Refresh Alive After the Request Dies

**Level:** middle
**Topic:** 06-concurrency → 04-context-and-cancellation

## Context

A read-through cache is refreshed on the way out of the handler that just missed it. Running that refresh on the request context is wrong in both directions: the browser disconnecting mid-write leaves a half-populated entry that the next reader trusts, while a refresh with no budget at all can outlive the process's patience. `context.WithoutCancel` gives you a context that keeps the request's *values* — tenant, trace ids, locale — while dropping its cancellation, and a fresh `WithTimeout` on top of it supplies the budget.

## Task

Implement the exported function(s) in [cachewarm.go](cachewarm.go) so that:

1. If the request context is already finished, return `("", ctx.Err())` and call neither function.
2. Call `serve(ctx)`. If it fails, return `("", err)` and skip the refresh.
3. Build the refresh context as `context.WithoutCancel(ctx)`, then `context.WithTimeout(detached, budget)`, and release that timer with `defer cancel()`.
4. Call `warm` with that context and discard its error — the refresh is best-effort.
5. Return the rendered body and a nil error.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  ServeAndWarm(live ctx, renders "page", warm, time.Hour)
Output: "page", nil   (warm sees Err() == nil and a deadline)
```

**Example 2:**

```
Input:  ServeAndWarm(live ctx, renderer that hangs up the client, warm, time.Hour)
Output: "page", nil   (warm still runs, still uncancelled)
```

**Example 3:**

```
Input:  ServeAndWarm(live ctx, renderer that fails, warm, time.Hour)
Output: "", errRender   (warm never runs)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`context.WithoutCancel`** | Returns a context with the parent's values but no `Done` channel, no deadline, and no `Err`. |
| 2 | **Re-imposing a budget** | Detaching removes the parent's deadline too, so the follow-up work needs a `WithTimeout` of its own or it is unbounded. |
| 3 | **Values survive, cancellation does not** | The tenant on the request context must still reach the cache write, or the refresh populates the wrong key. |

## Hint

`detached := context.WithoutCancel(ctx)` then `warmCtx, cancel := context.WithTimeout(detached, budget)` — and `defer cancel()` on the same line of thought.

## Validate

```bash
make verify
```
