# Writing to the Table Unguarded

**Level:** staff  
**Topic:** 06-design-patterns-in-go — factory

## Context

The factory memoises each kind's handler. Every other map access takes the mutex —
`Register` takes the write lock, both lookups in `Create` take the read lock — and
the service still dies under load with

```
fatal error: concurrent map read and map write
```

`-race` points at the cache.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[factorytablebug.go](factorytablebug.go). Find it and fix it.

The graded test runs **under the race detector** (`make test` passes `-race`) with 16
goroutines creating handlers while another registers plugins. Memoisation and the
replace-on-re-register behaviour must both survive.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
16 goroutines calling Create while one registers kinds

Want: ok
Got:  fatal error: concurrent map read and map write
```

**Example 2:**

```
go test -race

Want: ok
Got:  WARNING: DATA RACE — write at f.cache by goroutine 23, read by goroutine 11
```

**Example 3:**

```
f.Register("echo", …); f.Create("echo"); f.Create("echo")
Output: the constructor ran once      // memoisation is already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Factory pattern** | A memoising factory holds shared state, so it needs the same discipline as any cache. |
| 2 | **RWMutex** | `RLock` permits concurrent readers and excludes writers — a write under `RLock` is not protected at all. |
| 3 | **Go map safety** | Concurrent read and write is detected by the runtime and kills the process, not just the goroutine. |
| 4 | **Lock scope** | Every access to a guarded field needs a lock; one unguarded line is enough to break the invariant. |
| 5 | **Double-checked caching** | Re-checking under the write lock avoids two goroutines both building — a benign duplicate here, wasteful elsewhere. |
| 6 | **Race-graded tests** | Only concurrent registration plus creation exposes this; sequential tests all pass. |

## Hint

Count the lock calls in `Create`, then count the map accesses.

## Validate

```bash
make verify
```
