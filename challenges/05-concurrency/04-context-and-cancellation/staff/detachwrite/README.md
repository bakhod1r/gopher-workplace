# Detach Write

**Level:** staff
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

The audit record is written after the response has already been sent. It is not part of the request any more: the client hanging up, or the handler's deadline passing, must not skip it. "The client disconnected" is not an accepted reason for a missing audit entry.

It is still bounded work — the write gets its own budget — and it still has to carry the request's values (tenant, trace id), or the record cannot be attributed to anything.

The code in [detachwrite.go](detachwrite.go) compiles and writes the record on a healthy request. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `FlushAudit` so that:

1. The write runs on a live request as before.
2. It still runs, with an uncancelled context, when the request was cancelled or its deadline passed.
3. The write's context still carries the request's values.
4. The write is still bounded by `budget`, reporting `DeadlineExceeded` if it overruns.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
FlushAudit(liveCtx, time.Minute, write)      => write runs, nil
```

**Example 2:**

```
cancel(); FlushAudit(ctx, time.Minute, write) => write still runs, ctx.Err() nil
```

**Example 3:**

```
write blocks; budget = 30ms                   => DeadlineExceeded
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`context.WithoutCancel`** | Keeps the values, drops cancellation and the deadline — the API for "outlives the request". |
| 2 | **Detached is not unbounded** | Give the detached work its own timeout, or you have traded one leak for another. |
| 3 | **Values vs cancellation** | They travel together by default; detaching is how you separate them deliberately. |
| 4 | **`Background()` is not the same** | It drops the values too, and the audit record loses its tenant. |

## Hint

The budget is applied to a context that may already be done. What does `WithTimeout` return when its parent is already cancelled?

## Validate

```bash
make verify
go test -race ./...
```
