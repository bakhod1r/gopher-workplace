# Upload Group

**Level:** staff
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

A multipart upload sends every part in parallel and succeeds or fails as a unit. When the object store rejects one part the upload is already worthless, so the remaining parts must stop immediately — otherwise a failed 10_000-part upload keeps pushing gigabytes nobody will ever read.

The code in [uploadgroup.go](uploadgroup.go) compiles, uses `errgroup.WithContext`, returns the first error, and never stops a single sibling. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `UploadAll` so that:

1. All parts upload in parallel and a clean run returns nil.
2. The first failure cancels every sibling upload, and `UploadAll` returns that error.
3. Cancelling the caller's context still stops the whole upload with `context.Canceled`.
4. A fan-out of 10_000 parts collapses within one bounded wait and leaves no goroutine behind.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
UploadAll(ctx, 3 parts, ok)           => nil
```

**Example 2:**

```
UploadAll(ctx, 32 parts, oneRejects)  => errPartRejected, 31 siblings stopped
```

**Example 3:**

```
UploadAll(cancelledCtx, parts, work)  => context.Canceled
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`errgroup.WithContext`** | The returned context is the mechanism — it is cancelled when the first goroutine returns an error. |
| 2 | **Using the wrong context** | Passing the outer `ctx` to the workers compiles, runs, and disables the entire feature. |
| 3 | **`Wait` waits for everyone** | The group returns only when the last goroutine does; siblings that never stop mean `Wait` never returns. |
| 4 | **Fan-out ceiling** | 10_000 children must collapse inside one bounded wait, not eventually. |

## Hint

`errgroup.WithContext` returns two things. Count how many of them the worker actually uses.

## Validate

```bash
make verify
go test -race ./...
```
