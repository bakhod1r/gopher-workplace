# Read-Mostly Routing Table

**Level:** staff
**Topic:** 06-concurrency → 03-sync-and-atomics

## Context

Every request looks up its backend in the routing table; the control-plane watcher replaces the whole table every few minutes. That is thousands of readers per second against one writer per few minutes — the canonical read-mostly workload, and the type already carries a `sync.RWMutex`.

Under load the lookup path serialises: p99 latency tracks the number of cores rather than the work being done.

## Task

Find and fix the **single** defect between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [readerpressure.go](readerpressure.go) so that:

1. `Lookup` returns the backend for a host, or `"", false`.
2. Lookups run concurrently with each other — two readers can be inside the critical section at once.
3. `Install` still excludes every reader while it swaps the table.
4. 100_000 lookups against a concurrent writer all return the right backend, race-free.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  routes {a: be1}, Lookup("a")
Output: "be1", true
```

**Example 2:**

```
Input:  routes {a: be1}, Lookup("b")
Output: "", false
```

**Example 3:**

```
Input:  Install({a: new}); Lookup("a")
Output: "new", true
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | `RWMutex` has two doors | `Lock` is exclusive; `RLock` admits any number of readers while excluding writers. Using `Lock` on the read path throws the type away. |
| 2 | Correct but serialised | Every value assertion passes; only a concurrency assertion or a latency graph shows the defect. |
| 3 | Writers still exclude | The fix must not weaken `Install` — a torn table swap is far worse than a slow one. |
| 4 | Read-mostly is the precondition | `RWMutex` only pays off when readers dominate; with frequent writers it is slower than a plain mutex. |

## Hint

The type is an `RWMutex`. Look at which of its four methods the read path actually calls.

## Validate

```bash
make verify
```
