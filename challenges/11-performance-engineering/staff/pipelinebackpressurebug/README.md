# The Stage Starts A Goroutine Per Item And Runs Out Of Memory

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

A pipeline stage is configured with an in-flight limit of four. Handed a batch of two hundred thousand items, it starts two hundred thousand goroutines, each holding a large buffer, and the process dies. The limit is stored and never enforced: the stage has no backpressure at all, so the producer's batch size becomes the concurrency level.

## Task

Fix the single planted bug in [pipelinebackpressurebug.go](pipelinebackpressurebug.go):

1. Find and fix the one bug so at most `limit` items are ever in flight.
2. The limit is a ceiling, not a serialisation — with `limit` items available, `limit` must run at once.
3. Results must stay in input order.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  NewStage(2, double).Run([1 2 3])
Output: [2 4 6]
```

**Example 2:**

```
Input:  NewStage(3, …).Run(200 items)
Output: peak in flight <= 3
```

**Example 3:**

```
Input:  NewStage(1, inc).Run([1 2 3 4])
Output: [2 3 4 5], peak in flight 1
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Backpressure** | A stage must bound its own concurrency; otherwise the producer decides it. |
| 2 | **Semaphore via buffered channel** | Acquire by sending, release by receiving — `limit` capacity, no extra types. |
| 3 | **Ceiling, not queue of one** | Bounding must not serialise; the test asserts both directions. |

## Hint

`s.limit` is read in the constructor and never again.

## Validate

```bash
make verify
```
