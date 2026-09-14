# Session Token Index

**Level:** senior
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The session service rebuilds its token-to-account index at start-up. Resolving a token is a slow lookup, so the rebuild runs on a pool of workers that fill one shared map.

The code in [sessionmapwrite.go](sessionmapwrite.go) compiles, passes on small inputs, and kills the process on a real index. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `BuildIndex` so that:

1. Every token appears in the returned map with its resolved account.
2. The map is only ever written while holding the mutex.
3. The run is clean under `go test -race`.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
BuildIndex(["t1" "t2"], 2, resolve) => {"t1":"acct:t1" "t2":"acct:t2"}
```

**Example 2:**

```
BuildIndex(["t1"], 4, resolve) => {"t1":"acct:t1"}
```

**Example 3:**

```
BuildIndex(nil, 2, resolve) => {}
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Maps are not concurrency-safe** | Two goroutines writing one map is undefined behaviour, and the runtime deliberately detects and aborts on it. |
| 2 | **`fatal error`, not `panic`** | Concurrent map writes cannot be recovered — the process dies, mid-request. |
| 3 | **The mutex is right there** | The counter next to it is protected; the map, which matters far more, is not. |
| 4 | **Lock the write, not the lookup** | `resolve` stays outside the critical section so the pool keeps its parallelism. |

## Hint

One shared structure in that loop is written under `mu`. Count the others.

## Validate

```bash
make verify
go test -race ./...
```
