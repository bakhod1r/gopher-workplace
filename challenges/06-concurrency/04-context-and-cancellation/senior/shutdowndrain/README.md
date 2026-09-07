# A Flush That Must Outlive Shutdown

**Level:** senior
**Topic:** 06-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

On SIGTERM the server cancels its root context, which stops every handler. Then it flushes the write buffer to disk. That final flush is the one piece of work that must still run *after* the cancellation — and since the last deploy the buffer is silently lost on every rolling restart.

The code in [shutdowndrain.go](shutdowndrain.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `DrainOnShutdown` so that:

1. The flush context is not cancelled by the server context, so the flush still runs after SIGTERM.
2. The flush context carries the `grace` deadline and nothing longer.
3. The flush context still carries the server context's values.
4. The flush's error is returned unchanged; a spent grace budget surfaces as `context.DeadlineExceeded`.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  DrainOnShutdown(cancelled ctx, 5s, flush)
Output: nil
```

_Explanation:_ the flush sees `ctx.Err() == nil` and completes.

**Example 2:**

```
Input:  DrainOnShutdown(cancelled ctx, 5s, flush that fails)
Output: errDiskFull
```

**Example 3:**

```
Input:  DrainOnShutdown(cancelled ctx, 0, flush honouring its context)
Output: context.DeadlineExceeded
```

_Explanation:_ grace is already spent before the flush starts.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`context.WithoutCancel`** | Keeps the parent's values while detaching from its cancellation. |
| 2 | **Cleanup outside the cancelled scope** | Work triggered *by* shutdown cannot be scoped to the thing that shut down. |
| 3 | **Grace budgets** | Detached does not mean unbounded — cleanup gets its own deadline. |

## Hint

Every parent signal is inherited here. Which one of them should not be?

## Validate

```bash
make verify
go test -race ./...
```
