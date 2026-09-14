# The Audit Writer Nobody Could Cancel

**Level:** senior
**Topic:** 06-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

A notification goes out over push, email and SMS, with an audit record written in parallel. Everything runs in one errgroup so a failed delivery stops the rest. The delivery workers do stop — but the audit writer keeps its database transaction open until it finishes on its own, and long-lived transactions are now the top source of lock contention.

The code in [notifyworker.go](notifyworker.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Notify` so that:

1. Every worker in the group, the audit writer included, runs under the group context.
2. The first failure cancels the remaining workers, which observe `context.Canceled`.
3. An empty channel list returns `ErrNoChannels` without starting anything.
4. The error from `g.Wait()` is returned unchanged.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  Notify(ctx, 2 healthy channels, audit)
Output: nil
```

**Example 2:**

```
Input:  Notify(ctx, nil, audit)
Output: ErrNoChannels
```

**Example 3:**

```
Input:  Notify(ctx, [down, healthy], audit holding a transaction)
Output: errChannelDown
```

_Explanation:_ the audit writer observes `context.Canceled` and rolls back.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **One context for the whole group** | A single worker on the caller's context is enough to defeat the group's cancellation. |
| 2 | **`errgroup.WithContext`** | `gctx` is cancelled by the first error *and* when `Wait` returns. |
| 3 | **Cancellation and transactions** | A cancelled context is how a database driver learns to abort and release its locks. |

## Hint

Compare the context handed to the delivery workers with the one handed to the audit writer.

## Validate

```bash
make verify
go test -race ./...
```
