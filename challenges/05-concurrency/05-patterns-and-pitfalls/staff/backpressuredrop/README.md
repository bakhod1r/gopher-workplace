# Backpressure Drop

**Level:** staff
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The queue is the hand-off between the ingest listener and the writer. The writer is the slow side, and when it falls behind the listener has to slow down too — backpressure is how the load finally reaches the sender, which is the only component in the chain that can do anything about it.

The one thing the queue may not do is grow. Its capacity is the memory the process budgeted for buffering; past that is an out-of-memory kill, which loses everything buffered rather than just the excess.

The code in [backpressuredrop.go](backpressuredrop.go) compiles, keeps records in order and never loses one. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Push` so that:

1. Records come out in the order they went in.
2. `Push` blocks while the queue is full, and proceeds as soon as the writer drains one.
3. The records held never exceed the queue's capacity.
4. 20_000 records from a fast listener against a slow writer all arrive, in order.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
capacity 4, push 4, pop 4  => 0,1,2,3
```

**Example 2:**

```
capacity 4 and full        => the 5th Push waits
```

**Example 3:**

```
Pop() once                 => the waiting Push proceeds
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Backpressure is the feature** | A blocked producer is the signal travelling upstream, not a bug to engineer away. |
| 2 | **Unbounded buffers postpone failure** | They convert a slow consumer into an OOM, which loses everything instead of slowing down. |
| 3 | **A buffered channel is already the queue** | Capacity, ordering and blocking come for free. |
| 4 | **Overflow storage is capacity by another name** | Anything you add beside the buffer *is* the buffer, just unbounded. |

## Hint

The `default` arm exists so `Push` never waits. Where do the records go instead, and what bounds that place?

## Validate

```bash
make verify
go test -race ./...
```
