# The Snapshot That Moves Under You

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The config store hands readers a copy-on-write snapshot: taking one is free and the first write afterwards pays for the copy. Readers hold snapshots across a request while the writer continues to append, and occasionally rolls back a partial batch. Readers have started to observe values that were written after their snapshot was taken.

## Task

Fix the single planted bug in [copyonwritealiasbug.go](copyonwritealiasbug.go):

1. Make the first mutation after a snapshot copy the backing array, whatever spare capacity the list has.
2. A snapshot must keep reading the values it saw when it was taken, across rollbacks and appends.
3. `Snapshot` must stay free, and one outstanding snapshot must still cost exactly one copy.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  l has [1 2 3]; s := l.Snapshot(); l.Rollback(1); l.Append(99); s[2]
Output: 3
```

**Example 2:**

```
Input:  512 appends with no snapshot outstanding; l.Copies()
Output: 0
```

**Example 3:**

```
Input:  one Snapshot, then 100 appends; l.Copies()
Output: 1
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Spare capacity is shared memory** | `append` into `cap > len` writes into the same array a snapshot is reading. |
| 2 | **Copy-on-write means copy-on-*any*-write** | The trigger is "someone else is reading", not "we are about to grow". |
| 3 | **Laziness is measurable** | `AllocsPerRun` over `Snapshot` proves the copy has not been pulled forward into the read path. |

## Hint

Growing is one reason an append touches shared memory. It is not the only one.

## Validate

```bash
make verify
```
