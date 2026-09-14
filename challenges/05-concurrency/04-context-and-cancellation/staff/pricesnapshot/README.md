# Price Snapshot

**Level:** staff
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

`Quote` races the pricing engine against the caller's cancellation. The pricing goroutine writes its snapshot into a shared variable and publishes it by closing a channel — the standard pattern, and it is correct only for readers that have observed that close.

The code in [pricesnapshot.go](pricesnapshot.go) compiles and returns the right quote whenever the engine wins the race. When the caller wins, it returns a snapshot that is being written by another goroutine at that very moment. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Quote` so that:

1. When the engine finishes first, its snapshot is returned with a nil error.
2. When the caller cancels first, the zero `Snapshot` and `ctx.Err()` are returned.
3. No field of the snapshot is read on a path that has not observed the publishing close.
4. Under repetition the goroutine count returns to its baseline.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Quote(ctx, priced)            => Snapshot{42, "engine"}, nil
```

**Example 2:**

```
Quote(cancelledCtx, priced)   => Snapshot{}, context.Canceled
```

**Example 3:**

```
200 cancelled rounds under -race   => no data race reported
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Publication needs an edge** | `close(done)` observed by `<-done` orders the write before the read; nothing else in this function does. |
| 2 | **`ctx.Done()` orders nothing** | It is a different channel, closed by a different goroutine, about a different event. |
| 3 | **Torn results** | Even without `-race`, the caller can see one field written and the other not. |
| 4 | **Cancellation is not a result** | On that path there is no snapshot to report — that is what the error is for. |

## Hint

Which channel did the pricing goroutine close, and which one did the cancellation path observe?

## Validate

```bash
make verify
go test -race ./...
```
