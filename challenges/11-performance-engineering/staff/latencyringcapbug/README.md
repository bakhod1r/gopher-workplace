# The Bounded Latency Window Is The Largest Object On The Heap

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The latency window is documented as holding the last 64 samples and is sized accordingly in the capacity plan. In production the heap profile shows it holding every sample since the process started — tens of millions of them, in one array that is copied every time it grows. The eviction branch is right there in `Add`, and it is never taken.

## Task

Fix the single planted bug in [latencyringcapbug.go](latencyringcapbug.go):

1. Find and fix the one bug so a full ring evicts its oldest sample.
2. `Len()` must never exceed `Cap()`, and `Storage()` must not grow with the number of samples recorded.
3. `Samples()` stays oldest-first and always ends with the most recent sample.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  New(2); Add(1); Add(2); Add(3)
Output: Samples() == [2 3]
```

**Example 2:**

```
Input:  New(3); Add(1..10)
Output: Samples() == [8 9 10], Max() == 10
```

**Example 3:**

```
Input:  New(64); 2000000 Adds
Output: Len() == 64, Storage() stays near 64
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **len vs cap** | After `append`, `len` is never greater than `cap` — a comparison between them is a condition that cannot fire. |
| 2 | **The bound is a policy** | The capacity you promised is a field you chose; the slice's capacity is whatever the allocator last handed out. |
| 3 | **Eviction cost** | Shifting by one keeps the storage flat; letting the slice grow turns every append into an eventual full copy. |

## Hint

Can the condition in `Add` ever be true after an `append`?

## Validate

```bash
make verify
```
