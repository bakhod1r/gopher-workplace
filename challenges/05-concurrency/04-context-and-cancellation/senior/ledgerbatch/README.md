# A Per-Batch Budget That Escaped the Run

**Level:** senior
**Topic:** 06-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

A nightly ledger run posts journal entries in batches, each batch under its own retry budget so one slow batch cannot eat the run. The run itself has a hard deadline: the books close at 02:00. Since a refactor, runs that should have stopped at the cut-off keep posting batches, and an operator's cancel does nothing at all.

The code in [ledgerbatch.go](ledgerbatch.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `postOne` so that:

1. The batch context is derived from the run context, so it inherits both the run's deadline and its cancellation.
2. The per-batch budget only ever shortens that deadline.
3. An expired or abandoned run stops posting and reports `ctx.Err()`.
4. The batch timer is released on every return path.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  PostBatches(ctx, 3 batches, time.Minute, ok ledger)
Output: 3, nil
```

**Example 2:**

```
Input:  PostBatches(expired ctx, 3 batches, time.Minute, ledger)
Output: 0, context.DeadlineExceeded
```

_Explanation:_ the run's deadline reaches the batch.

**Example 3:**

```
Input:  PostBatches(ctx, 3 batches, time.Minute, run abandoned mid-batch)
Output: 0, context.Canceled
```

_Explanation:_ the cancel must reach the in-flight client.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`WithoutCancel` semantics** | It drops the parent's deadline *and* its cancellation, keeping only the values. |
| 2 | **Deadline inheritance** | `WithTimeout(parent, d)` gives `min(parent deadline, now+d)` — a shortening, never an extension. |
| 3 | **Detaching deliberately** | Detach only work that must outlive the caller; a sub-step of the caller is never that. |

## Hint

The per-batch budget is applied to something. Ask what that something still knows about the run.

## Validate

```bash
make verify
go test -race ./...
```
