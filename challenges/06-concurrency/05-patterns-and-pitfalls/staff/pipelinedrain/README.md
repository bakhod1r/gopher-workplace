# Pipeline Drain

**Level:** staff
**Topic:** 06-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

This stage of the import pipeline forwards the records that pass a filter. The stage *above* it is a file reader written years ago: it knows nothing about contexts, sends every record it reads, and closes its channel only when the file ends. That is the only way it ever finishes.

So a cancelled stage cannot simply walk away. If it stops receiving, the reader is parked on a send for the lifetime of the process — holding the open file, its buffer, and its goroutine.

The code in [pipelinedrain.go](pipelinedrain.go) compiles, filters correctly and reacts to cancellation on both its receive and its send. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Filter` so that:

1. Matching records are forwarded in order, and the output closes when the input does.
2. A cancelled import stops forwarding and closes its output.
3. The legacy reader still finishes after a cancellation.
4. 300 abandoned imports leak neither goroutines nor readers.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
10 records, keep even  => 0,2,4,6,8, then close
```

**Example 2:**

```
cancel() after 5 of 10_000  => the stage stops and the reader still finishes
```

**Example 3:**

```
300 abandoned imports        => no leaked goroutines
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Cancellation is cooperative *upwards* too** | An upstream that cannot be cancelled must be drained instead. |
| 2 | **Draining as cleanup** | `for range in {}` costs a loop and releases a goroutine, a file and a buffer. |
| 3 | **Who owns termination** | You can only abandon a producer that watches its own cancellation. |
| 4 | **Leaks compound** | One parked reader per abandoned import, and imports are abandoned all day. |

## Hint

The stage returns as soon as it is cancelled. What is the reader doing at that moment, and what would let it get to its `close`?

## Validate

```bash
make verify
go test -race ./...
```
