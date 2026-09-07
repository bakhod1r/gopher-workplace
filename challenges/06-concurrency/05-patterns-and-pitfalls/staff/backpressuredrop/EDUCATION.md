# Backpressure Drop

## Intuition

A full queue is information: the writer cannot keep up. Blocking the listener is how that information travels upstream, until eventually the sender is throttled — which is the only place in the chain where the load can actually be reduced.

The planted `default` arm treats that signal as an inconvenience and stores the record in a side slice instead. The queue's capacity now bounds nothing: under sustained overload the overflow grows until the process is killed, and the kill loses every buffered record, not just the ones past the limit. Ordering and delivery still look perfect right up to that moment, which is why the defect survives functional testing.

A buffered channel already *is* the bounded queue: capacity, FIFO ordering and blocking are its semantics. The fix is to use them.

## Approach

1. Delete the `default` arm and the overflow storage.
2. Send on the channel and let it block when full.

## Solution

```go
// A full queue is the writer's backlog reaching the listener: wait.
q.ch <- v
```

## Walkthrough

- `TestPushAndPopKeepOrder` passes with the bug — with room in the buffer the overflow path is never taken.
- `TestPushBlocksWhenFull` is the discriminator, and it checks both directions: `Push` must not return while the queue is full, and it must proceed once a record is popped.
- `TestBufferNeverGrowsPastCapacity` samples `Buffered() + Overflowed()` on every pop, so any storage beside the buffer counts against the ceiling — a "fix" that renames the overflow fails.
- The same test asserts the full sequence in order, so blocking must not reorder or drop anything.
- `Pop`'s overflow-refill logic becomes dead code once the fix is in place; leaving it in the file is harmless, and removing the fields is a tidy-up outside the markers.

## Pitfalls

- Unbounded overflow storage behind a bounded queue — the defect here.
- Dropping the record instead: bounded and legitimate for telemetry, and wrong for ingest, where every record is durable data.
- Growing the capacity until it "never fills": the same failure at a larger scale and a later hour.
- Blocking while holding a lock the consumer needs: the send must not happen under `q.mu`, or the queue deadlocks the moment it is full.
