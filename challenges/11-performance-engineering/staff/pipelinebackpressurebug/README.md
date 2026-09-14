# The Pipeline Stage With No Backpressure

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The ingest pipeline hands records from a fast reader to a slower enrichment step over a channel. A buffer limit was added to the stage config so that a large batch could not be pulled into memory faster than it is drained. The limit is in the config, the stage reads it, and resident memory still tracks batch size exactly — a ten-million-record batch is a ten-million-record queue.

## Task

Fix the single planted bug in [pipelinebackpressurebug.go](pipelinebackpressurebug.go):

1. Find and fix the one bug so the hand-off buffer never exceeds the configured limit.
2. The buffer must not grow with the stream size, so a stage for 1000 items and one for 100000 must have the same capacity.
3. A stream shorter than the limit must not reserve more slots than it has items, and `Run` must still return every result in input order.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  NewStage(10, 4).BufferCap()
Output: 4
```

**Example 2:**

```
Input:  NewStage(100000, 4).BufferCap()
Output: 4
```

**Example 3:**

```
Input:  NewStage(2, 4).BufferCap()
Output: 2
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Backpressure is the buffer size** | A send blocks only when the buffer is full; a buffer as large as the input never blocks. |
| 2 | **Memory bounded by config, not by input** | The whole point of a limit is that the stage's footprint is independent of n. |
| 3 | **`min` of the two bounds** | The stream length is a ceiling too — a two-item stream should not reserve four slots. |
| 4 | **Observing queue depth** | Peak `len(ch)` is a deterministic witness that the producer actually had to wait. |

## Hint

The limit is computed in `NewStage` and then not used where the buffer is actually sized.

## Validate

```bash
make verify
```
