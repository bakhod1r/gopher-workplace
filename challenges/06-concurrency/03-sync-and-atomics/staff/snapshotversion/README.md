# Error Count Snapshots

**Level:** staff
**Topic:** 06-concurrency → 03-sync-and-atomics

## Context

Error counts per route are published as an immutable snapshot behind an `atomic.Pointer`: writers serialise on a mutex, and readers — the dashboards, the alert evaluator, the admission controller — take the current snapshot and walk it without any lock. The `Snapshot` type is documented as immutable once published.

Readers see counts that change under them, and `-race` reports a map read racing with a map write.

## Task

Find and fix the **single** defect between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [snapshotversion.go](snapshotversion.go) so that:

1. `Record` increments the route's count and advances `Version` by one.
2. A snapshot a reader already holds never changes.
3. Readers stay lock-free and never see a torn or mutating map.
4. 100_000 errors across every core produce a final total and version of exactly 100_000.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  Record("/a")
Output: Counts["/a"] = 1, Version = 1
```

**Example 2:**

```
Input:  Record("/a") twice
Output: Counts["/a"] = 2, Version = 2
```

**Example 3:**

```
Input:  hold a snapshot, then Record five more times
Output: the held snapshot is unchanged
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Publishing a pointer publishes the object | After the store, the object is reachable by lock-free readers; mutating it afterwards races with all of them. |
| 2 | Copy-on-write | Build the next version privately, then publish it with one atomic store. The mutex serialises writers; the store orders readers. |
| 3 | The lock does not cover readers | Writers hold `mu`, readers hold nothing — so `mu` cannot protect anything a reader touches. |
| 4 | Immutability is a claim you must enforce | A comment saying "immutable" is not a barrier; the only enforcement is never writing to a published object. |

## Hint

Ask which object `snap` points at, and who else is holding that same pointer right now.

## Validate

```bash
make verify
```
