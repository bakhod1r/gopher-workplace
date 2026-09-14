# The Interner Became A Cache Of Every Request Id

**Level:** staff  
**Topic:** 10-advanced-topics

## Context

An interner was added to deduplicate metric label values, and memory grew by a few megabytes an hour until the process was killed. One label, it turned out, carried a request id. Every record introduced a new name, and every new name was stored — so the structure meant to bound memory by the number of distinct names bounded it by the number of records ever seen.

## Task

Fix the single planted bug in [interncap.go](interncap.go):

1. Find and fix the one bug so the interner never holds more than `max` names.
2. Once full, a new name must still be returned correctly, as a fresh string, and names already held must keep being shared.
3. A hit must still allocate nothing.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  in := New(2); Intern a, b, c
Output: "c", Len() == 2
```

**Example 2:**

```
Input:  Intern "alpha" twice
Output: both results share storage, Len() == 1
```

**Example 3:**

```
Input:  New(1024); 500000 distinct names
Output: Len() <= 1024
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Every cache needs a bound** | Deduplication only saves memory when the distinct set is small; the code cannot assume it is. |
| 2 | **Degrade, do not fail** | Past the bound, returning an uninterned copy keeps correctness and gives up only the saving. |
| 3 | **`m[string(b)]` on the hit path** | The lookup conversion does not allocate; the store's conversion must, and happens only on a miss. |

## Hint

Nothing compares the size of the map to anything before storing.

## Validate

```bash
make verify
```
