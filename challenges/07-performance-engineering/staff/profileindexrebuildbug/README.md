# The Index That Rebuilds Itself

**Level:** staff  
**Topic:** 07-performance-engineering

## Context

The profile viewer builds a symbol index while streaming a symbol table off
disk. On a small test profile it loads instantly. On a real production profile
with tens of thousands of symbols the load never seems to finish, and a
CPU profile of the loader is a solid block of map assignment.

## Task

Fix the single planted bug in
[profileindexrebuildbug.go](profileindexrebuildbug.go):

1. Make `Insert` update the lookup map incrementally instead of rebuilding it.
2. Lookups must still return each symbol's position in insertion order.
3. `Steps` must stay proportional to the number of symbols, not its square.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  LoadAll([]string{"main", "runtime.mallocgc"}).Lookup("runtime.mallocgc")
Output: 1, true
```

**Example 2:**

```
Input:  ix := NewIndex(); ix.Insert("a"); ix.Insert("b"); ix.Steps
Output: 2
```

**Example 3:**

```
Input:  LoadAll(5000 distinct symbols).Steps
Output: 5000
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Incremental versus rebuilt state** | A derived structure that is recomputed per update turns a linear load quadratic. |
| 2 | **The new element's index** | After `append`, the position of the value just added is `len(s) - 1`. |
| 3 | **Instrumented counters beat stopwatches** | Asserting on a work counter makes an asymptotic claim deterministic. |

## Hint

Only one entry of the map is out of date after an append.

## Validate

```bash
make verify
```
