# A Step Rooted in the Wrong Context

**Level:** senior
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

The nightly sync copies tables to the replica warehouse under a job deadline, with a per-table budget on top. The syncer keeps a process-lifetime base context for its own background work. Since that field was added, jobs run past their deadline and an operator's cancel is ignored — the copies just keep going.

The code in [datasyncstep.go](datasyncstep.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `(*Syncer).step` so that:

1. Each table's step context is derived from the caller's context.
2. The per-table budget only shortens the caller's remaining time.
3. An expired or cancelled job stops at the first table and reports `ctx.Err()`.
4. A copy failure stops the sync and is returned unchanged.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  SyncTables(ctx, 3 tables, time.Minute)
Output: 3, nil
```

**Example 2:**

```
Input:  SyncTables(expired ctx, 3 tables, time.Minute)
Output: 0, context.DeadlineExceeded
```

_Explanation:_ the job deadline must reach the copy.

**Example 3:**

```
Input:  SyncTables(ctx, 3 tables, operator cancels mid-copy)
Output: 0, context.Canceled
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Per-call vs per-object contexts** | A context stored on a struct belongs to the object's life, never to one call. |
| 2 | **Deadline inheritance** | Deriving from the wrong parent silently discards the deadline you were given. |
| 3 | **Timeout as an upper bound** | `WithTimeout` shortens; it can never extend a parent that is already over. |

## Hint

Two contexts are in scope inside `step`. Only one of them knows when the job must stop.

## Validate

```bash
make verify
go test -race ./...
```
