# The Table That Forgot Where Its Keys Live

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The symbol counter uses a flat open-addressed table so a lookup is one hash and a short probe with no pointer chasing. It behaves perfectly in unit tests and in the small profiles the team demos with. On a real profile with a hundred thousand distinct frames, counts go missing, the same frame shows up twice, and the totals no longer add up.

## Task

Fix the single planted bug in [flatmapresizebug.go](flatmapresizebug.go):

1. Every key already in the table must remain reachable after the table grows.
2. `Len` must stay equal to the number of distinct keys.
3. All 100000 keys must be retrievable with their exact values.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Add 5 keys, Get each
Output: all found (the table never grew)
```

**Example 2:**

```
Input:  Add 20 keys, Get each
Output: all found
```

**Example 3:**

```
Input:  Add "k0".."k49" three times each; Len(), Sum()
Output: 50, 150
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Open addressing** | A key's position is derived from the table size, so the size is part of the key's address. |
| 2 | **Rehashing on growth** | Doubling the table changes every modulus; the old positions are meaningless in the new one. |
| 3 | **Load factor thresholds** | The bug is invisible until the first resize, which is why small inputs look healthy. |

## Hint

Ask what `hash(key) % len(slots)` evaluates to before and after the slice doubles.

## Validate

```bash
make verify
```
