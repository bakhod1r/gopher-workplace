# Summing A Slice Of Integers Allocates Once Per Element

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The memory profile of the aggregation path is dominated by `runtime.convT64` — one tiny allocation per sample, hundreds of millions per capture. Nothing in the function stores anything or crosses a package boundary; it adds integers. Every intermediate total is being boxed into an interface value on the way round the loop.

## Task

Fix the single planted bug in [ifaceboxhotloopbug.go](ifaceboxhotloopbug.go):

1. Find and fix the one bug so `Sum` performs zero allocations.
2. The results, including negatives and large values, must not change.
3. Do not change the function signature.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Sum([1 2 3])
Output: 6
```

**Example 2:**

```
Input:  Sum([-5 5 -2])
Output: -2
```

**Example 3:**

```
Input:  Sum(4096 values)
Output: AllocsPerRun == 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Boxing** | Storing a non-pointer value in an `any` copies it to the heap so the interface can hold a pointer to it. |
| 2 | **`runtime.convT64` in a profile** | The signature of exactly this: small values being converted to interfaces in a loop. |
| 3 | **Type assertions cost too** | Each `acc.(int64)` is a runtime check on top of the allocation. |

## Hint

The accumulator has a type that cannot hold an integer directly.

## Validate

```bash
make verify
```
