# Kill the Session When the Client Hangs Up

**Level:** middle
**Topic:** 05-concurrency → 04-context-and-cancellation

## Context

A reporting endpoint runs a heavy `SELECT`. When the browser closes the tab, `net/http` cancels the request context — but the database has no idea: its backend process keeps grinding through the plan and holding a connection. The fix used by every mature Go service is to arm a *killer* on the request context with `context.AfterFunc`, so the instant the client goes away the driver is told to terminate the running session.

## Task

Implement the exported function(s) in [sessionrevoke.go](sessionrevoke.go) so that:

1. If the request context is already finished, return `("", ctx.Err())` without arming the killer and without running the statement.
2. Arm `kill` with `context.AfterFunc(ctx, kill)` before running the statement, and keep the returned `stop` function.
3. Run `query(ctx)`, then disarm with `stop()`.
4. If `stop()` reports the killer already fired (it returns `false`), discard whatever the query returned and report `("", ctx.Err())` — a revoked session's rows are not a complete answer.
5. Otherwise return the query's own rows and error unchanged.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  RunGuardedQuery(live ctx, statement returning "42 rows", kill)
Output: "42 rows", nil   (kill never runs)
```

**Example 2:**

```
Input:  RunGuardedQuery(live ctx, statement whose client hangs up mid-scan, kill)
Output: "", context.Canceled   (kill runs)
```

**Example 3:**

```
Input:  RunGuardedQuery(cancelled ctx, statement, kill)
Output: "", context.Canceled   (statement never runs, kill never armed)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`context.AfterFunc`** | Registers a callback run in its own goroutine when the context ends; returns a `stop` that reports whether it disarmed in time. |
| 2 | **`stop()`'s boolean** | `true` = the callback will never run; `false` = it has already started. That single bit is your "was I revoked?" signal. |
| 3 | **`ctx.Err()` vs the returned error** | The driver may hand back rows or a bogus error after revocation; the context is the authority on why the work ended. |

## Hint

`stop := context.AfterFunc(ctx, kill)` before the call, `if !stop() { ... }` after it. Nothing needs a goroutine of your own.

## Validate

```bash
make verify
```
