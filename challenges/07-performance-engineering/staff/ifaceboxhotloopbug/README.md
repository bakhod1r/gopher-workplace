# The Hot Loop That Boxes Every Observation

**Level:** staff  
**Topic:** 07-performance-engineering

## Context

The ingest aggregator was written with a generic fallback path so that callers handing it odd types still get counted. Under synthetic load with tiny values the allocation profile was flat, so it shipped. In production, where the values are real latencies in the tens of thousands, the aggregator is the single largest allocation site in the service and the GC runs constantly.

## Task

Fix the single planted bug in [ifaceboxhotloopbug.go](ifaceboxhotloopbug.go):

1. Find and fix the one bug so `Add` records an observation without putting it on the heap.
2. `Sum`, `Count` and `Max` must keep reporting exactly what they report today.
3. A loop of 100 `Add` calls with large values must run with zero allocations.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  a.AddAll([]int{1, 2, 3, 4}); a.Sum(), a.Count(), a.Max()
Output: 10, 4, 4
```

**Example 2:**

```
Input:  AllocsPerRun over 100 Add calls with values 0..99
Output: 0 (small integers come out of the runtime's box cache)
```

**Example 3:**

```
Input:  AllocsPerRun over 100 Add calls with values 1000..1099
Output: 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Interface boxing** | Storing a non-pointer value in an `any` copies it somewhere the interface word can point at. |
| 2 | **The small-integer cache** | Values below 256 box into a shared static array, which is exactly why the cheap benchmark lied. |
| 3 | **Escape analysis and indirect calls** | An argument passed through a function value must be assumed to escape, so the box lands on the heap. |
| 4 | **`testing.AllocsPerRun`** | The dial is an exact integer ceiling, not an impression of speed. |

## Hint

There are two doors into the same accumulation logic; the hot path picked the one that has to build an interface value first.

## Validate

```bash
make verify
```
