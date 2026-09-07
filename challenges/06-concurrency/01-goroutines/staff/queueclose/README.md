# Queue Close

**Level:** staff
**Topic:** 06-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The ingest consumer stops when the sink refuses a record, and it stops the producers by closing the queue they are sending on. It is tidy, it reads well, and it kills the process: `panic: send on closed channel`, raised in a producer goroutine where no `recover` of the consumer's can ever see it.

The code in [queueclose.go](queueclose.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `IngestBatch` so that:

1. Refusing a record stops the producers without panicking, for 50,000 records and 32 producers — the graded constraint.
2. The accepted count is exactly the number of records the sink took before the refusal.
3. No goroutine is left behind once the ingest has wound down.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
IngestBatch(records, 4, alwaysAccepts) => len(records), false
```

**Example 2:**

```
IngestBatch(records, 4, refusesAt10)   => 9, true
```

**Example 3:**

```
IngestBatch(nil, 4, alwaysAccepts)     => 0, false
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Only the sender side closes** | A receiver that closes its input channel turns every in-flight send into a panic. |
| 2 | **The `done` channel idiom** | The receiver closes a *separate* channel; senders `select` on it and return. Closing broadcasts to every sender at once. |
| 3 | **A closed channel is always ready** | Which is what makes `select { case ch <- v: case <-done: }` a reliable cancellable send. |
| 4 | **Panics do not cross goroutines** | The producer's panic is unrecoverable from the consumer, and it takes the process with it. |

## Hint

The function already has everything the fix needs. Look at what the producers are selecting on.

## Validate

```bash
make verify
go test -race ./...
```
