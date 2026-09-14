# Checking Cancellation Too Late

**Level:** senior
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

Large uploads are pushed to the object store part by part, and the count returned is where the next attempt resumes. The context *is* consulted, so cancellation looks handled — yet aborted uploads still push one more expensive part, and the resume offset comes back one short of what the store actually holds.

The code in [uploadresume.go](uploadresume.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `ResumeUpload` so that:

1. The cancellation check happens before the part is uploaded, not after.
2. An already-abandoned upload stores nothing at all.
3. The count returned matches the parts the store actually accepted.
4. A store rejection stops the upload and is returned unchanged.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  ResumeUpload(ctx, 5 parts, ok store)
Output: 5, nil
```

**Example 2:**

```
Input:  ResumeUpload(cancelled ctx, 5 parts, ok store)
Output: 0, context.Canceled
```

_Explanation:_ not a single part reaches the store.

**Example 3:**

```
Input:  ResumeUpload(ctx, 5 parts, client aborts while part-2 is in flight)
Output: 3, context.Canceled
```

_Explanation:_ part-2 is durably stored, so the resume offset is 3.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Where the check goes** | A guard after the work has already paid for the work it was meant to prevent. |
| 2 | **Ordering of checks** | Cancellation guards the *next* unit; the completed unit's result is still real. |
| 3 | **Resume offsets** | Under-reporting completed work makes the retry re-upload something the store already has. |

## Hint

The check is there. Count how many parts have already reached the store by the time it runs.

## Validate

```bash
make verify
go test -race ./...
```
