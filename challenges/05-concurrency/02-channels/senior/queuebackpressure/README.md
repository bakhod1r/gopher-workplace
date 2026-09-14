# Ingest Queue Backpressure

**Level:** senior
**Topic:** 05-concurrency → 02-channels

## Context

The ingest connector pushes bursts of documents at the indexing pipeline. The in-memory queue is deliberately small: when it is full the connector is told to shed load, which is what stops a traffic spike from turning into an out-of-memory kill. The admission helper offers each document without ever blocking.

Nothing is ever shed, however big the burst.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [queuebackpressure.go](queuebackpressure.go) so that:

1. At most `capacity` documents are queued, whatever the burst size.
2. Everything that does not fit is shed, in input order.
3. Every document ends up in exactly one of the two slices.
4. A `capacity` of zero or less means a single slot.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  docs d1,d2,d3 capacity 2
Output: queued [d1 d2], shed [d3]
```

**Example 2:**

```
Input:  docs d1 capacity 5
Output: queued [d1], shed nil
```

**Example 3:**

```
Input:  no docs, capacity 2
Output: queued nil, shed nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Buffer size *is* the policy | The capacity argument to `make` is the only thing that decides when backpressure starts. |
| 2 | Non-blocking send | `select` with `default` converts "wait for room" into "is there room?" — but only if the room is actually limited. |
| 3 | Sizing to the input | A buffer as large as the batch can never be full, so the `default` arm becomes dead code. |
| 4 | Load shedding | Rejecting early is a feature: it keeps memory bounded and tells the producer the truth. |

## Hint

Under what circumstances can the `default` arm ever run, given how the channel is made?

## Validate

```bash
make verify
```
