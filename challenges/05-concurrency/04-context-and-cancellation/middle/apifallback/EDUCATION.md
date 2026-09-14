# Give the Primary Vendor a Share, Not the Whole Budget

## Intuition

Every fallback is a bet that there will still be time to make the second call. Passing the request context straight to the primary loses that bet by construction: the primary is allowed to spend everything, and "everything" is exactly what a hanging vendor spends. Splitting the budget makes the bet explicit — the primary may have this much, the request keeps the rest.

The other half of the lesson is that `context.DeadlineExceeded` means two completely different things depending on *which* context produced it. From the primary's derived context it means "this vendor was too slow, try the other one". From the request context it means "the caller is gone, stop". The code must ask the parent, never infer from the child's error.

## Approach

1. Guard on `ctx.Err()`.
2. `primaryCtx, cancel := context.WithTimeout(ctx, primaryShare)`; call the primary; `cancel()` straight after.
3. Return the answer if the primary succeeded.
4. Ask the *parent* again: `if err := ctx.Err(); err != nil { return "", err }`.
5. `return secondary(ctx)`.

## Solution

```go
import (
	"context"
	"time"
)

// Verify asks one address-verification vendor to normalise an address.
type Verify func(ctx context.Context) (string, error)

// VerifyWithFallback checks an address against the cheap primary vendor and
// falls back to the expensive one when the primary cannot answer. The primary
// gets only a slice of the request budget: if it were given the whole budget a
// slow vendor would leave no time for the fallback, which is the failure mode
// this whole arrangement exists to prevent.
//
// The fallback runs on the caller's context, so it inherits whatever is left of
// the request budget. A request that ended while the primary was working is
// over for good — the fallback is not attempted.
//
// Examples:
//
//	VerifyWithFallback(ctx, primary that answers, secondary, time.Second) => the primary's answer
//	VerifyWithFallback(ctx, primary that fails, secondary, time.Second)   => the secondary's answer
//	VerifyWithFallback(ctx, primary during which the client leaves, s, 1s) => "", context.Canceled
func VerifyWithFallback(ctx context.Context, primary, secondary Verify, primaryShare time.Duration) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	primaryCtx, cancel := context.WithTimeout(ctx, primaryShare)
	address, err := primary(primaryCtx)
	cancel()

	if err == nil {
		return address, nil
	}

	if err := ctx.Err(); err != nil {
		return "", err
	}

	return secondary(ctx)
}
```

## Walkthrough

- **Primary answers.** One call, no fallback, and the timer is released immediately rather than at function exit.
- **Primary fails.** A vendor 503 is not a request-level problem: the parent is still healthy, so the secondary runs on the full remaining budget and its context's `Err()` is nil — which the test asserts, because deriving the fallback from `primaryCtx` is the classic mistake and would hand it a context that is already done.
- **Share runs out.** With a share of zero the primary's context is born expired; a well-behaved client returns `context.DeadlineExceeded`, and the fallback still happens. This is the case that fails loudly if you passed `ctx` to the primary: the whole request would be dead.
- **Both down.** The secondary's error is what the caller sees. The primary's is already known to be non-fatal, and reporting both would tell the caller nothing new about what to do next.
- **Client leaves during the primary.** The post-call parent check fires and the secondary is never called. Spending money at the expensive vendor for a response nobody will read is the specific bug this check prevents.

## Pitfalls

- Deriving the fallback's context from `primaryCtx` — it is dead the moment the primary's share elapsed.
- `defer cancel()` for the primary's timer: it stays live throughout the fallback call, which is exactly the window where it must not exist.
- Treating the primary's `context.DeadlineExceeded` as the request's and returning it: the fallback never runs, and your "resilient" client is a slow single-vendor client.
- Skipping the second parent check: you make a paid API call for a cancelled request.
- Giving the primary a share larger than the request budget and assuming it is honoured — `WithTimeout` only ever shortens, so the request deadline still wins. That is fine here, but it means a "share" bigger than the budget is not a share at all.
