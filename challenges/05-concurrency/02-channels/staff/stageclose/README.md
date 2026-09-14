# Stage Close

**Level:** staff
**Topic:** 06-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

An ingest pipeline groups records into fixed-size batches before handing them to the writer stage. The upstream closes when the source file runs out, and a file's length almost never lands on a batch boundary. The final partial batch is ordinary data — it must reach the writer like every other batch, and only then may the stage close.

A dropped tail is the worst kind of data loss: silent, small, and proportional to nothing, so it survives every spot check.

The code in [stageclose.go](stageclose.go) compiles and batches correctly. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Batcher` so that:

1. Full batches are forwarded as they fill, in order.
2. The final partial batch is forwarded before the stream closes.
3. An empty input produces no batches at all — not one empty batch.
4. A 200_003-record file with size 64 forwards every record and closes cleanly.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Batcher(closed(1..5), 2)  => [1 2], [3 4], [5]
```

**Example 2:**

```
Batcher(closed(1..6), 3)  => [1 2 3], [4 5 6]
```

**Example 3:**

```
Batcher(closed(), 3)      => no batches, stream closes
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`for range` over a channel** | Ends on close — everything still held in local state at that moment is yours to flush. |
| 2 | **Flush before close** | `defer close(out)` runs *after* the loop; the tail must be sent before it. |
| 3 | **Empty vs partial** | A zero-length batch is not data; guard the flush with `len(batch) > 0`. |
| 4 | **Silent loss** | Nothing errors — the pipeline just delivers slightly less than it read. |

## Hint

Follow a file of five records with a batch size of two. What is in `batch` on the last iteration of the loop, and what happens to it next?

## Validate

```bash
make verify
go test -race ./...
```
