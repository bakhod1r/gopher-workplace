# Detach Write

## Intuition

Deriving from a cancelled parent produces a context that is *born* cancelled. `WithTimeout(ctx, budget)` on an already-cancelled `ctx` does not grant a fresh budget — the child inherits the parent's finished state, `write` sees `ctx.Err() != nil` immediately, and the audit record is skipped exactly for the requests most worth auditing: the ones that were abandoned or timed out.

The intent here — work that outlives its request — has a dedicated API. `context.WithoutCancel(ctx)` returns a context with the same values and no cancellation or deadline. Layering the budget on top of *that* gives the audit write its own clock, unaffected by whatever happened to the request.

The pairing matters in both directions: [deadlineextend](../deadlineextend) is the same API used wrongly, to give an in-request call more time than the request had. The question to ask each time is whether this work still belongs to the caller.

## Approach

1. Detach from the request's cancellation with `context.WithoutCancel(ctx)`.
2. Apply the audit budget on top of the detached context.
3. Keep `defer cancel()`, so the timer is released when the write finishes.

## Solution

```go
auditCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), budget)
```

## Walkthrough

- `TestFlushRunsOnALiveRequest` passes with the bug — an uncancelled request is indistinguishable.
- `TestFlushSurvivesACancelledRequest` is the smallest discriminator: the write does run, but with a context that is already `Canceled`, so any real client would abort the write.
- `TestFlushSurvivesAnExpiredRequest` covers the deadline form, which is the more common one in production.
- `TestFlushKeepsTheRequestValues` rules out `context.Background()` as the fix: the record must still name its tenant.
- `TestFlushIsStillBounded` rules out dropping the timeout: detached work with no bound is the next incident, and the assertion demands `DeadlineExceeded` from the budget rather than `Canceled` from the request.

## Pitfalls

- Deriving the after-response work from the request context — the defect here.
- `context.Background()` instead of `WithoutCancel`: the write survives, and the record loses tenant and trace id.
- Detaching without a timeout: a hung audit backend then leaks a goroutine per request.
- Detaching work that *should* be cancelled with the request: the mirror mistake — see [deadlineextend](../deadlineextend).
