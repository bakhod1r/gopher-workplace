# Abort the Multipart Upload You Will Never Finish

**Level:** middle
**Topic:** 05-concurrency → 04-context-and-cancellation

## Context

A nightly backup goes to object storage as a multipart upload: parts first, then one completion call that stitches them into an object. Parts that are uploaded but never completed do not appear in a bucket listing, and they are billed until a lifecycle rule sweeps them up days or weeks later — the classic invisible storage bill. Every failure path therefore has to abort the upload explicitly, including the path where the caller's context was cancelled, which is exactly the path where a naive cleanup call does nothing at all.

## Task

Implement the exported function(s) in [multipartabort.go](multipartabort.go) so that:

1. Return `(0, ctx.Err())` if the caller's context is already finished, and `(0, nil)` for `parts <= 0` — in neither case is there an upload to abort.
2. Upload parts `1..parts` in order, checking `ctx.Err()` before each and collecting the ETags.
3. Call `complete(ctx, etags)` once every part is uploaded.
4. On *any* failure — a cancelled context, a failed part, or a failed completion — call `abort` and return the parts uploaded so far with that error.
5. Run `abort` on `context.WithTimeout(context.WithoutCancel(ctx), abortBudget)` and ignore its error.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  UploadObject(live ctx, 3 parts, upload, complete, abort, time.Hour)
Output: 3, nil   (abort never called)
```

**Example 2:**

```
Input:  UploadObject(live ctx, 3 parts, upload failing on part 2, ...)
Output: 1, errStore   (abort called once, on an uncancelled context)
```

**Example 3:**

```
Input:  UploadObject(live ctx, 3 parts, upload whose client leaves after part 2, ...)
Output: 2, context.Canceled   (abort called once)
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Cleanup triggered by cancellation** | The compensating call cannot use the cancelled context; `WithoutCancel` plus a budget is the pattern. |
| 2 | **One cleanup, many failure paths** | A closure called from each error branch keeps the paths from drifting apart. |
| 3 | **Progress plus reason** | The caller wants both how far the upload got and why it stopped. |

## Hint

Write the abort once as a closure, and call it from every branch that returns an error.

## Validate

```bash
make verify
```
