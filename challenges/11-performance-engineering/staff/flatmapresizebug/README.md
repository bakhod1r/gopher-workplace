# Symbols Disappear From The Table Once It Outgrows Its First Size

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

Small captures resolve every symbol. Large ones come back with most frames unresolved, and re-inserting a missing symbol makes it appear — until the table doubles again. The entries are still in memory; the lookups walk to a free slot and give up because the table was enlarged without moving anything.

## Task

Fix the single planted bug in [flatmapresizebug.go](flatmapresizebug.go):

1. Find and fix the one bug so every key stored before a growth is still readable after it.
2. `Len` must stay the number of distinct keys, and `Slots` must stay a power of two.
3. Lookups must stay allocation-free, and probe paths must stay short: the table stays below a 3/4 load factor.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  m := New(8); m.Put("a", 1); m.Get("a")
Output: 1, true
```

**Example 2:**

```
Input:  New(8).Get("a")
Output: 0, false
```

**Example 3:**

```
Input:  m := New(8); Put sym0..sym499; Get("sym499")
Output: 499, true — after several doublings
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Open addressing** | A key's home slot is `hash(k) & (size-1)`; collisions walk forward from there. |
| 2 | **Rehashing** | Doubling the table changes every home slot, so entries have to be placed again, not moved across. |
| 3 | **Load factor** | Probe length blows up as occupancy approaches 1; growing early is what keeps lookups constant time. |

## Hint

What does slot 5 mean in a table of 16 that meant something in a table of 8?

## Validate

```bash
make verify
```
