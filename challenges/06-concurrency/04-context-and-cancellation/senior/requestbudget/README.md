# A Report Query Bound to the Request

**Level:** senior
**Topic:** 06-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

The reporting endpoint runs one warehouse query per request under a budget. Half of the traffic is people who open a dashboard and close the tab three seconds later; when that happens the query must die with them. Analysts noticed the warehouse stays busy for a full minute after every abandoned dashboard.

The code in [requestbudget.go](requestbudget.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `ServeReport` so that:

1. The query context is derived from the caller's request context, so a hang-up reaches the warehouse.
2. The query context also carries the `budget` deadline.
3. An already-finished request returns `ctx.Err()` with zero warehouse calls.
4. The query's row and error are returned unchanged.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  ServeReport(ctx, time.Minute, rows)
Output: "revenue-eu", nil
```

**Example 2:**

```
Input:  ServeReport(cancelled ctx, time.Minute, rows)
Output: "", context.Canceled
```

_Explanation:_ no warehouse call is made at all.

**Example 3:**

```
Input:  ServeReport(ctx, time.Minute, client hangs up mid-query)
Output: "", context.Canceled
```

_Explanation:_ the cancellation must reach the running query.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Context derivation** | `WithTimeout(parent, d)` inherits the parent's cancellation; `context.Background()` inherits nothing. |
| 2 | **Cancellation propagation** | A context tree only cancels downwards — a detached child never hears the request end. |
| 3 | **Deadline plus cancel** | A derived context must carry both signals: the timer *and* the caller's hang-up. |

## Hint

The derived context has the right deadline. Ask what happens to it when the *caller* is cancelled.

## Validate

```bash
make verify
go test -race ./...
```
