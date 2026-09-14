# The Window That Never Closed

**Level:** senior
**Topic:** 06-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

The nightly backup uploads chunks under a window context, watched by a goroutine that ends the window if the scheduler cancels the run. Cancelled runs clean up perfectly. Successful runs do not: each one leaves a context registered on the parent, and after a few weeks the scheduler process is holding thousands of them.

The code in [backupwindow.go](backupwindow.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `RunBackupWindow` so that:

1. The window context is released on every path — completion, failure, and cancellation.
2. The watcher goroutine ends in both of its branches.
3. Chunks are uploaded in order and the count returned is what cold storage accepted.
4. A cancelled run uploads nothing and returns `context.Canceled`.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  RunBackupWindow(ctx, 3 chunks, cold storage)
Output: 3, nil
```

_Explanation:_ the window context is finished by the time this returns.

**Example 2:**

```
Input:  RunBackupWindow(ctx, 3 chunks, storage failing on chunk-1)
Output: 1, errStorageDown
```

**Example 3:**

```
Input:  RunBackupWindow(cancelled ctx, 3 chunks, cold storage)
Output: 0, context.Canceled
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Cancel on every path** | A cancel func that runs on only one branch leaks on the other. |
| 2 | **Watcher goroutines** | A `select` between `done` and `ctx.Done()` needs the cleanup in *both* arms. |
| 3 | **Success is a path too** | Leaks that only happen when nothing goes wrong are the hardest to see. |

## Hint

The watcher has two ways to finish. Only one of them tidies up.

## Validate

```bash
make verify
go test -race ./...
```
