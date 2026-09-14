# Trace Spooler

**Level:** senior
**Topic:** 06-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The trace spooler asks every collector in the fleet for its current export endpoint before a flush. One collector that has been rotated out of DNS fails the whole flush, and the spooler retries the round from scratch — thousands of times a day.

The code in [tracespooler.go](tracespooler.go) compiles, reads plausibly, and is wrong: the run returns the right error, but the goroutines behind it never die. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `SpoolSpans` so that:

1. Every collector is still visited concurrently, one goroutine each.
2. On success the map holds one entry per collector.
3. The first failure aborts the run and returns that error with a nil map.
4. After the function returns — success or failure — **no goroutine started by it is still alive**.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
SpoolSpans([]string{"a", "b"}, ok)   => map[a:ok-a b:ok-b], nil
```

**Example 2:**

```
SpoolSpans([]string{"a", "bad"}, f)  => nil, errUnreachable
```

**Example 3:**

```
SpoolSpans(nil, ok)                  => map[], nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Goroutine leak** | A goroutine blocked on a send nobody will receive is never collected; it holds its stack and its captured memory forever. |
| 2 | **Unbuffered vs buffered channel** | An unbuffered send only completes when a receiver takes the value. A buffer of `len(items)` lets every sender finish unconditionally. |
| 3 | **Early return under fan-out** | Returning from the collector loop abandons every producer that has not been received from yet. |
| 4 | **Slices and `len`** | Sizing the buffer from `len(items)` is what makes the send non-blocking for all of them. |

## Hint

Count how many sends are outstanding when the collector returns early, and ask what those senders are waiting for.

## Validate

```bash
make verify
go test -race ./...
```
