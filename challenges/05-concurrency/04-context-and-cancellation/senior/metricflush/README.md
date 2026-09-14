# The Metric for the Request That Died

**Level:** senior
**Topic:** 06-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

Every request writes one metric describing how it ended. The dashboards look healthy — because the requests that fail are precisely the ones whose metric never gets written: cancelled and timed-out requests drop their own telemetry, so the graph only shows the successes.

The code in [metricflush.go](metricflush.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `ServeWithMetrics` so that:

1. The metric write is not cancelled by the request context.
2. It carries its own `budget` deadline.
3. It keeps the request context's values, so the labels are intact.
4. The handler's body and error are returned unchanged when the metric is written.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  ServeWithMetrics(ctx, time.Second, ok handler, recorder)
Output: "orders", nil
```

**Example 2:**

```
Input:  ServeWithMetrics(ctx, time.Second, handler whose client hangs up, recorder)
Output: "", context.Canceled
```

_Explanation:_ the metric is still written, with the cancellation as its outcome.

**Example 3:**

```
Input:  ServeWithMetrics(expired ctx, time.Second, handler, recorder)
Output: "orders", nil
```

_Explanation:_ a blown request deadline must not take the metric with it.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Telemetry outlives the request** | The write happens *because* the request ended; it cannot be scoped to it. |
| 2 | **`context.WithoutCancel`** | Drops cancellation and deadline, keeps the values the labels need. |
| 3 | **Bounded detachment** | Detached work still gets its own budget, or it becomes an unbounded write. |

## Hint

Which requests fail to record a metric? Now look at what their context has in common.

## Validate

```bash
make verify
go test -race ./...
```
