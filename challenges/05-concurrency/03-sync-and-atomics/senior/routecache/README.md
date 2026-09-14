# Route Cache

**Level:** senior
**Topic:** 06-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

The edge proxy reads its routing table on every request and writes it only when the control plane pushes a new route — the textbook case for `sync.RWMutex`. During a rollout, dozens of routes are installed at once while the data plane keeps serving.

The code in [routecache.go](routecache.go) compiles, takes a lock on every path, and still corrupts the table under a rollout. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Install` so that:

1. Installing a route is safe while other goroutines are installing and looking up.
2. Readers keep using the shared read lock — do not turn `Lookup` into an exclusive section.
3. An overwrite replaces the backend and does not grow the table.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
t.Install("/api", "api-v2"); t.Lookup("/api")   => "api-v2", true
```

**Example 2:**

```
t.Install("/api", "v1"); t.Install("/api", "v2"); t.Len()   => 1
```

**Example 3:**

```
t.Lookup("/nope")   => "", false
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`RLock` is shared** | Any number of goroutines hold it at once — that is the point, and why it cannot protect a write. |
| 2 | **`Lock` is exclusive** | Writers need the write lock; `RWMutex` does not upgrade a read lock for you. |
| 3 | **Map writes** | Two concurrent map writes are a fatal runtime error, not a recoverable one. |
| 4 | **`-race` as the oracle** | The single-threaded tests pass; only the concurrent test exposes it. |

## Hint

`RLock` compiles anywhere `Lock` does. Ask what the lock is *promising* on each line, not whether it compiles.

## Validate

```bash
make verify
go test -race ./...
```
