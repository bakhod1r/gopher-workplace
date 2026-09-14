# Session Activity Store

**Level:** staff
**Topic:** 06-concurrency → 03-sync-and-atomics

## Context

Every request bumps the activity counter for its session; the reaper walks the whole store from its own goroutine looking for idle sessions. The store carries a `sync.RWMutex` — reads are frequent, so the read lock is used wherever possible.

Under load the process either dies with `fatal error: concurrent map writes` or, under `-race`, reports a data race on the session map.

## Task

Find and fix the **single** defect between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [sessionmap.go](sessionmap.go) so that:

1. `Touch` increments a session's counter and `Hits` reports it.
2. Concurrent touches from every core are neither lost nor corrupted.
3. The reaper can walk the store while requests are being served, race-free.
4. 100_000 touches across the fleet add up exactly.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  Touch("s1")
Output: Hits("s1") = 1
```

**Example 2:**

```
Input:  Touch("s1") three times
Output: Hits("s1") = 3
```

**Example 3:**

```
Input:  Touch("a"), Touch("b"), Touch("a")
Output: Total() = 3
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | `RLock` is shared, not read-only-checked | The compiler does not stop you writing under it; the lock simply admits several goroutines at once, which is exactly what a write must not allow. |
| 2 | `m[k]++` is a write | Read-modify-write on a map entry mutates the map — the increment is not a read. |
| 3 | Maps are not concurrency-safe | Concurrent map writes are a fatal runtime error the race detector reports first. |
| 4 | Read-mostly still needs write exclusion | Using `RWMutex` correctly means classifying each operation, not defaulting to the cheaper door. |

## Hint

Read the body under the lock and classify it: is `s.sessions[id]++` a read or a write?

## Validate

```bash
make verify
```
