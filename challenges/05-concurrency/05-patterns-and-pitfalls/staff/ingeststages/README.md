# A Queue Sized From the Workload

**Level:** staff
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The ingest pipeline enriches telemetry records at line rate. Each stage hands off through a channel, and the depth of those channels is the only thing standing between a busy hour and the process resident size. Since a change that "removed a bottleneck", the ingester's memory tracks the size of whatever is being replayed into it.

The code in [ingeststages.go](ingeststages.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `StartIngest` so that:

1. The stage's output queue is bounded by `MaxStageBuffer`, whatever the source looks like.
2. Every record is enriched and delivered in order.
3. The output channel is closed once the source is drained.
4. No goroutine outlives the run.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  cap(StartIngest(in, enrich))
Output: <= MaxStageBuffer
```

_Explanation:_ for every source, including one buffered for the whole workload.

**Example 2:**

```
Input:  StartIngest(source of 100_000 records, enrich)
Output: 100_000 enriched records, in order
```

**Example 3:**

```
Input:  StartIngest(closed empty source, enrich)
Output: a channel that closes immediately
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Queue depth is memory** | A channel of capacity N holds N elements alive; the depth *is* the steady-state footprint. |
| 2 | **Back-pressure** | A small queue makes a slow stage push back on its producer instead of buffering for it. |
| 3 | **Sizing from the input** | `cap(in)` couples this stage's memory to a decision made somewhere else entirely. |

## Hint

Nothing here is unbounded in the loop. Look at what the queue's capacity is derived from, and what that means when the source is buffered for a whole replay.

## Validate

```bash
make verify
go test -race ./...
```
