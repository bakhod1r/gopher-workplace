# Every Id Is One Behind, And The First One Is Zero

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

An id generator hands out 0 for the first request. Downstream, 0 is the zero value that means "unset", so the first record of every process is treated as unassigned. Every later id is also one lower than the count of ids issued, so reconciling the two never lines up.

## Task

Fix the single planted bug in [atomicreadmodifybug.go](atomicreadmodifybug.go):

1. Find and fix the one bug so `Next` returns the id it claimed, starting at 1.
2. The last id returned must equal `Claimed()`.
3. No two concurrent calls may return the same id, and the update must stay atomic — no mutex.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  first Next()
Output: 1
```

**Example 2:**

```
Input:  Next() twice
Output: 1, then 2
```

**Example 3:**

```
Input:  Next() five times
Output: last == Claimed() == 5
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`atomic.Int64.Add` returns the new value** | The claim and the read are one operation; splitting them is what creates the gap. |
| 2 | **Load-then-Add is not atomic as a pair** | Each half is atomic, the sequence is not — two callers can read the same `old`. |
| 3 | **Off-by-one meets the zero value** | Returning the pre-increment value makes the first id 0, which collides with "unset" everywhere downstream. |

## Hint

Two atomic operations in a row are not one atomic operation.

## Validate

```bash
make verify
```
