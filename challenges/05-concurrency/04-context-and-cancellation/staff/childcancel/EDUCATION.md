# Child Cancel

## Intuition

`defer cancel()` is the right habit in a function that *uses* a context, and exactly wrong in one that *builds* one. Deferred calls run when the enclosing function returns — which for a constructor is immediately, before the caller has looked at what it received. The handler is then handed a context that is already `Canceled`, and every request aborts before doing any work.

The `(ctx, cancel)` return pair *is* the ownership contract: the builder creates the context, the caller decides when it ends. Returning `cancel` and also calling it is a contradiction — the value handed over is already spent.

The habit exists for a good reason (an uncancelled context stays registered on its parent, and its timer stays armed), and that reason still applies — just on the caller's side, where the tests exercise it.

## Approach

1. Delete the `defer cancel()`.
2. Return the context and its cancel func untouched.
3. Leave releasing it to the caller, as the signature promises.

## Solution

```go
// The timer is released by the caller, when the response has been written.
return ctx, cancel
```

## Walkthrough

- `TestTheHandlerGetsALiveContext` is the discriminator and needs nothing but a single call — the defect is total, not intermittent.
- `TestBudgetIsApplied` checks the deadline is real and expires as `DeadlineExceeded`, so a "fix" that drops the timeout fails too.
- `TestCallerCancelEndsTheRequest` and `TestServerShutdownEndsTheRequest` pin both cancellation paths, which distinguishes a correct fix from one that returns a `context.Background()`-derived context.
- `TestManyRequestsReleaseTheirTimers` builds and cancels 5_000 request contexts and then settles the goroutine count: the caller's `cancel` must genuinely release each one, which is why the habit the defect misapplies exists at all.

## Pitfalls

- `defer cancel()` inside a function that returns the context — the defect here.
- Returning a `func() {}` in place of the real cancel "so nobody can break it": the context then lives until its deadline, holding a registration on the parent.
- Calling `cancel` in the builder on an error path *after* returning the context: same problem, harder to see.
- Callers that ignore the returned cancel: `go vet`'s `lostcancel` check catches that side of the contract.
