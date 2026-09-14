# Rendering A Capture Takes Minutes And The Map Is Built Every Time

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The renderer walks the rows of a capture and asks the index for each symbol. On a small capture nobody notices; at two hundred thousand rows the report takes minutes and the CPU profile is almost entirely `runtime.mapassign` and `runtime.makemap`. The index is correct on every lookup — because it is constructed again from the rows on every lookup.

## Task

Fix the single planted bug in [profileindexrebuildbug.go](profileindexrebuildbug.go):

1. Find and fix the one bug so the name index is built only when the rows have changed since the last build.
2. A lookup made after `Add` must still see the new row.
3. Lookup results must not change, and `Rebuilds` must count real builds — do not stop incrementing it.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Add({a 1}); Lookup("a")
Output: 1, true
```

**Example 2:**

```
Input:  100 rows; 50 lookups
Output: Rebuilds == 1
```

**Example 3:**

```
Input:  Lookup; Add({late 42}); Lookup("late")
Output: 42, true with Rebuilds == 2
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Derived state** | An index is a cache of the rows; it is valid until the rows move. |
| 2 | **Invalidation, not recomputation** | The writer marks the cache stale; the reader rebuilds only when that flag is set. |
| 3 | **n lookups × n rows** | Per-lookup rebuilding turns a linear render into a quadratic one with no wrong answers to show for it. |

## Hint

`Add` already records something that `Lookup` never reads.

## Validate

```bash
make verify
```
