# The Flush Makes One Round Trip Per Sample

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

Raising the collector's frame limit from 100 to 1000 changed nothing: a capture of four million samples still spends its whole flush window in the write path, and the collector's own metrics show four million tiny frames arriving. The limit is read, and then the plan ignores it — every batch holds one sample, so the batch count tracks the capture size instead of falling as the limit rises.

## Task

Fix the single planted bug in [batchsizescalebug.go](batchsizescalebug.go):

1. Find and fix the one bug so the plan uses as few batches as the limit allows.
2. The sizes must still sum to `n`, and no batch may exceed `limit`.
3. The guards must not change: a non-positive `n` plans nothing, and a limit below one is treated as one.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Split(10, 4)
Output: [4 4 2]
```

**Example 2:**

```
Input:  Split(8, 4)
Output: [4 4]
```

**Example 3:**

```
Input:  Split(4000000, 1000)
Output: 4000 batches, none larger than 1000
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Batching bounds work** | The point of a batch size is to make the number of round trips fall as the size rises. |
| 2 | **Ceiling division** | `(n+size-1)/size` is the batch count, and the last batch is the remainder. |
| 3 | **Per-item overhead** | A batch of one pays the framing cost of a batch for the payload of one sample. |

## Hint

Read the batch count the plan reserves capacity for, and ask what makes it large.

## Validate

```bash
make verify
```
