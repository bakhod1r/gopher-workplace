# First Subscriber to Fail Cancels the Fan-Out

**Level:** middle
**Topic:** 06-concurrency → 04-context-and-cancellation

## Context

An "order.paid" event has to reach every subscriber's webhook endpoint. The dispatcher POSTs to all of them concurrently, but the delivery is all-or-nothing: if one endpoint rejects the event the whole batch will be retried from the outbox later, so the deliveries still in flight are wasted work — and worse, they will be duplicated on the retry. `errgroup.WithContext` gives you both halves at once: the first non-nil error is remembered, and the shared context is cancelled so the siblings can stop.

## Task

Implement the exported function(s) in [webhookdispatch.go](webhookdispatch.go) so that:

1. It returns `ctx.Err()` immediately, without any delivery, when the request context is already finished.
2. It builds `g, gctx := errgroup.WithContext(ctx)` and starts one `g.Go` per endpoint.
3. Every goroutine passes `gctx` — not `ctx` — to `deliver`, so a sibling's failure reaches it.
4. It returns `g.Wait()`: nil when all endpoints accepted, otherwise the first error reported.
5. An empty or nil endpoint list returns nil without starting anything.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  DispatchEvent(ctx, nil, deliver)
Output: nil
```

**Example 2:**

```
Input:  DispatchEvent(ctx, ["a", "b", "c"], deliver that accepts everything)
Output: nil   (3 deliveries)
```

**Example 3:**

```
Input:  DispatchEvent(ctx, ["a", "b", bad], deliver)
Output: errRejected   (3 deliveries; the 2 slow ones observe cancellation)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`errgroup.WithContext`** | Wraps `WithCancel`: the first goroutine returning non-nil cancels the derived context and its error is what `Wait` reports. |
| 2 | **Passing the derived context down** | Handing `ctx` instead of `gctx` to the workers silently disables the whole mechanism — it still compiles and still passes on the happy path. |
| 3 | **First error wins** | Later errors, including the `context.Canceled` the siblings return, are discarded by the group. |

## Hint

`g, gctx := errgroup.WithContext(ctx)`; capture the loop's endpoint in the closure; `return g.Wait()`.

## Validate

```bash
make verify
```
