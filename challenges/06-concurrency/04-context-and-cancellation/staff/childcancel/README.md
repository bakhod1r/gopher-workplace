# Child Cancel

**Level:** staff
**Topic:** 06-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

Every handler runs under a context built here: the request's budget layered on the server's own lifetime. The returned `cancel` belongs to the caller — the handler calls it once the response has been written, which releases the timer immediately instead of leaving it armed for the rest of the budget.

The code in [childcancel.go](childcancel.go) compiles and wires the deadline up correctly. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `RequestContext` so that:

1. The returned context is live — `ctx.Err()` is nil when the handler receives it.
2. The budget still applies, expiring with `context.DeadlineExceeded`.
3. The caller's `cancel` ends the context with `context.Canceled`.
4. The server's shutdown still reaches every request context.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
ctx, cancel := RequestContext(srv, time.Minute)  => ctx.Err() == nil
```

**Example 2:**

```
budget 30ms, wait                                 => DeadlineExceeded
```

**Example 3:**

```
cancel()                                          => Canceled
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`defer` fires at function return** | In a *constructor*, that is before the caller has used anything. |
| 2 | **Who owns `cancel`** | Whoever the context is handed to; the builder must not call it. |
| 3 | **Returning both** | The `(ctx, cancel)` pair is the contract: the caller is required to call it. |
| 4 | **Cancel is not cleanup here** | Releasing the timer is the *caller's* job, on their own path. |

## Hint

`defer` runs when this function returns. What state is the context in by the time the handler looks at it?

## Validate

```bash
make verify
go test -race ./...
```
