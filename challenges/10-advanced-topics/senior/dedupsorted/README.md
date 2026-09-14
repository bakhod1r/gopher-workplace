# Collapse Runs In Place

**Level:** senior
**Topic:** 10-advanced-topics / 10-advanced-topics

## Context

A merge step in a query planner deduplicates sorted id lists that are hundreds of megabytes each. Allocating a second list per step doubles peak memory for data that is already in the right order.

## Task

Implement [dedupsorted.go](dedupsorted.go):

1. Remove adjacent duplicates from the sorted slice `a`.
2. Return a prefix of `a`'s own backing array — do not allocate.
3. Handle nil, single-element, and all-equal inputs.

Replace the stub body in [dedupsorted.go](dedupsorted.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  Dedup([1 1 2 3 3 3])
Output: [1 2 3]
```

**Example 2:**

```
Input:  Dedup([5 5 5])
Output: [5]
```

**Example 3:**

```
Input:  Dedup(nil)
Output: nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Read and write cursors** | One index scans, a slower one writes; the write index never passes the read index. |
| 2 | **In-place compaction** | The kept elements always fit in the space already scanned. |
| 3 | **Prefix returns** | Returning `a[:w]` keeps the caller's capacity and costs nothing. |

## Hint

Keep a write index `w` starting at 1 and compare each element against `a[w-1]`.

## Validate

```bash
make verify
```
