# Profile Cache Warm-Up

**Level:** senior
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The profile service warms its cache before a campaign send. A pool of loaders works through the requested user IDs, and an ID already in the cache is skipped so the origin is never asked twice. The map is guarded by a single mutex, and the `cached` helper takes that mutex itself, because other callers in the package use it on its own.

The code in [cacheloadlock.go](cacheloadlock.go) compiles and never returns. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `WarmProfiles` so that:

1. Every requested ID ends up in the returned map, loaded at most once.
2. The map is only ever read or written under the mutex.
3. The call returns — no goroutine waits on a lock it already holds.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
WarmProfiles(["u1" "u2"], 2, load) => {"u1":"p:u1" "u2":"p:u2"}
```

**Example 2:**

```
WarmProfiles(["u1" "u1"], 2, load) => {"u1":"p:u1"}
```

**Example 3:**

```
WarmProfiles(nil, 2, load) => {}
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`sync.Mutex` is not reentrant** | Locking a mutex you already hold blocks forever — Go has no recursive mutexes, deliberately. |
| 2 | **Self-locking helpers** | A helper that takes the lock must never be called from code that already holds it. |
| 3 | **Documenting lock state** | Every function needs one rule: "call with the lock held" or "takes the lock". Mixing them is the bug. |
| 4 | **Deadlock vs slowness** | This one wedges on the first job, so it is found immediately — the dangerous version only wedges on a cache hit. |

## Hint

Read `cached` and then read the line above the call to it.

## Validate

```bash
make verify
go test -race ./...
```
