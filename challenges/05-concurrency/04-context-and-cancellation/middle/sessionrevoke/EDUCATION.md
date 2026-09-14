# Kill the Session When the Client Hangs Up

## Intuition

Cancellation in Go is cooperative, and the database is not a cooperating party — it only knows about the TCP connection it was handed. So somebody has to translate "this Go context ended" into "terminate that backend process". `context.AfterFunc` is exactly that translator: hand it a context and a function, and the function runs the moment the context is done.

The subtle half is what happens *after* the query returns. The `stop` function that `AfterFunc` hands back is a one-bit answer to the question that matters: did I get out before the killer fired? `true` means the callback is disarmed and can never run; `false` means it has already started, so the session is being torn down and any rows in your hand are a partial scan.

## Approach

1. Guard on `ctx.Err()` first — an already-dead request neither queries nor arms anything.
2. `stop := context.AfterFunc(ctx, kill)`.
3. `rows, err := query(ctx)`.
4. `if !stop() { return "", ctx.Err() }` — revoked, so the result is worthless.
5. Otherwise return `rows, err`.

## Solution

```go
import (
	"context"
)

// Query runs one statement on a checked-out database session.
type Query func(ctx context.Context) (string, error)

// KillSession asks the database to terminate the backend process still running
// the statement. It is called at most once, from the context's own goroutine.
type KillSession func()

// RunGuardedQuery runs a statement on behalf of an HTTP client and makes sure
// the database stops working the instant the client goes away. A killer is
// armed with context.AfterFunc before the statement starts; if the request ends
// first the killer fires and the rows are thrown away, because a revoked
// session cannot be trusted to have produced a complete answer.
//
// The armed killer is always disarmed before returning, so a request that
// finishes normally never terminates a session that is already back in the
// pool.
//
// Examples:
//
//	RunGuardedQuery(ctx, statement returning "42 rows", kill) => "42 rows", nil
//	RunGuardedQuery(cancelled ctx, statement, kill)           => "", context.Canceled  (kill not armed)
//	RunGuardedQuery(ctx, statement whose client hangs up, kill) => "", context.Canceled  (kill fired)
func RunGuardedQuery(ctx context.Context, query Query, kill KillSession) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	stop := context.AfterFunc(ctx, kill)

	rows, err := query(ctx)

	if !stop() {
		return "", ctx.Err()
	}
	return rows, err
}
```

## Walkthrough

- **Happy path.** The statement returns before the client goes anywhere, `stop()` returns `true`, the killer is disarmed for good, and the rows go back untouched.
- **Statement error.** Same shape: `stop()` is `true`, so the driver's own `errSyntax` is the honest answer and the context has nothing to say.
- **Hang-up mid-scan.** Cancelling the request wakes the `AfterFunc` goroutine, which runs `kill`. When the driver eventually returns, `stop()` is `false`, so we drop the rows and return `context.Canceled`. Note the test blocks on the `killed` channel instead of sleeping — the callback's completion is observable, so nothing has to be timed.
- **Already gone.** The early guard means zero query calls *and* zero armed callbacks; arming on a dead context would have fired the killer against a session that was never checked out.

## Pitfalls

- Returning `rows, err` unconditionally: on revocation you hand the caller a truncated result set that looks successful.
- Forgetting `stop()` altogether. The callback stays registered on the parent context for as long as that context lives — on a long-lived context this is a real leak, and the killer may fire against a *recycled* pooled session later.
- Arming before the `ctx.Err()` guard: with an already-cancelled context `AfterFunc` runs the callback immediately, killing a session this call never opened.
- Reading `context.Cause(ctx)` and expecting `context.Canceled` when someone cancelled with a cause — here plain `ctx.Err()` is what the contract asks for.
- Trying to observe "was it killed?" with a shared `bool`: the callback runs on another goroutine, so that is a data race. Use the `stop()` result, or a channel.
