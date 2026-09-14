# Eight Workers Counting Are Slower Than One

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

Each worker owns its own counter, so there is no lock and no atomic — and the counting still does not scale. Going from one worker to eight makes the whole job slower, and `perf` shows the cores spending their time on cache coherence traffic rather than on the increments. The counters are private in the program's logic and shared in the hardware's.

## Task

Fix the single planted bug in [falsesharingbug.go](falsesharingbug.go):

1. Find and fix the one bug so two workers' counters are at least `CacheLine` bytes apart.
2. The counters must stay independent and `Total` must keep summing correctly.
3. Do not change the accessors or introduce a lock.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  NewCounters(4).Stride() * 8 bytes
Output: at least 64
```

**Example 2:**

```
Input:  Inc(1), Inc(1), Inc(2)
Output: 0, 2, 1
```

**Example 3:**

```
Input:  CountAll(8, 10000)
Output: 80000
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **False sharing** | Two variables in one cache line are one unit to the hardware, however separate they are in the code. |
| 2 | **Coherence traffic** | Every write invalidates the line in every other core's cache; the cost is invisible to the profiler's line numbers. |
| 3 | **Padding costs memory, not correctness** | A 64-byte stride for an 8-byte counter is an eightfold memory trade for a several-fold speedup. |

## Hint

Adjacent `int64` values sit eight bytes apart. How wide is a cache line?

## Validate

```bash
make verify
```
