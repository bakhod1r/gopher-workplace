# Give The Memory Back

**Level:** staff
**Topic:** 10-advanced-topics / 10-advanced-topics

## Context

A session cache peaks at a million entries during a traffic spike and settles back to a few thousand. The process never gives the memory back, because deleting from a Go map frees the entries but keeps every bucket it ever allocated.

## Task

Implement [mapcompact.go](mapcompact.go):

1. Return a map with the same entries as `m`.
2. Rebuild into a fresh map when `m` holds fewer than `threshold` entries; return `m` itself otherwise.
3. Return an empty non-nil map for a nil input.

Replace the stub body in [mapcompact.go](mapcompact.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  a map grown to 100000 then emptied to 1
Output: a new small map
```

_Explanation:_ The old buckets become garbage.

**Example 2:**

```
Input:  a map holding threshold+10 entries
Output: the same map
```

_Explanation:_ Copying a large map is not worth the memory it saves.

**Example 3:**

```
Input:  Compact(nil)
Output: empty non-nil map
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Maps do not shrink** | delete clears a slot; it never releases a bucket, so peak size is what the map costs forever. |
| 2 | **Rebuild as the only reclaim** | A fresh map sized to the live entries lets the old bucket array be collected. |
| 3 | **Cost thresholds** | Rebuilding is O(n); doing it for a large map trades time for memory that is still in use. |

## Hint

The decision is about `len(m)`, and the rebuild has to be a genuinely different map for the memory to be reclaimable.

## Validate

```bash
make verify
```
