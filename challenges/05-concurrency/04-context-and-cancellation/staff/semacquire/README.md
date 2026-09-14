# Semaphore Acquire

**Level:** staff
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

The gate admits a bounded number of requests into the export job. Under a burst the queue in front of it grows, and the requests waiting there are exactly the ones most likely to be abandoned — their clients time out, retry, and queue again behind the ones already there.

So waiting for a slot has to be cancellable. If a request that has given up keeps its place in the queue, the gate spends the whole recovery serving work nobody is waiting for, while the retries pile up behind it.

The code in [semacquire.go](semacquire.go) compiles and enforces the limit correctly. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Acquire` so that:

1. Acquiring a free slot returns `nil` and takes the slot.
2. Cancelling while queued returns `context.Canceled` promptly.
3. A deadline while queued returns `context.DeadlineExceeded`.
4. A request that gave up holds no slot — `Held()` is unchanged.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
free slot                      => nil, Held() grows by one
```

**Example 2:**

```
gate full, cancel() while queued  => context.Canceled, Held() unchanged
```

**Example 3:**

```
500 queued requests all give up   => all return, one slot still held
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Blocking sends are not cancellable** | Once parked on a channel send, nothing but a receiver frees the goroutine. |
| 2 | **`select` with `ctx.Done()`** | Cancellation must be an arm of the blocking operation, not a check around it. |
| 3 | **Acquire is all-or-nothing** | Returning an error while holding a slot leaks capacity permanently. |
| 4 | **Queues fill with the abandoned** | Under a burst most waiters are already gone; serving them is pure waste. |

## Hint

`ctx.Err()` is consulted after the send. When does the goroutine reach that line if the gate is full?

## Validate

```bash
make verify
go test -race ./...
```
