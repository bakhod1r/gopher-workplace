# Dropped Rows Keep Their Payloads Alive

**Level:** staff  
**Topic:** 10-advanced-topics

## Context

A filter pass removes most rows from a batch and the heap does not move. Every row is a view into a payload of a few kilobytes; the batch reports the right length, iterating it yields only the surviving rows, and the profiler still shows the dropped payloads live. The slots past the new length are unreachable to the program and perfectly reachable to the collector.

## Task

Fix the single planted bug in [viewcompact.go](viewcompact.go):

1. Find and fix the one bug so the slots between the new length and the capacity no longer reference dropped payloads.
2. The kept rows, their order, and the reuse of the caller's backing array must not change.
3. Compaction must still allocate nothing.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Compact([aa bb ac], first byte == 'a')
Output: [aa ac]
```

**Example 2:**

```
Input:  8 rows, 2 kept
Output: slots 2..7 are nil
```

**Example 3:**

```
Input:  Compact(rows, keep nothing)
Output: length 0, every slot nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Reachability is not visibility** | The collector traces the whole backing array, not the part your length exposes. |
| 2 | **`clear` on the tail** | `clear(rows[n:])` drops exactly the references the compaction orphaned. |
| 3 | **Pointer-free elements need none of this** | A `[]int` tail holds no references; a `[]*T`, `[][]byte` or `[]string` tail does. |

## Hint

The rows between the new length and the capacity still hold what they held before the pass.

## Validate

```bash
make verify
```
