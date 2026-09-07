# Configuration Load Stampede

**Level:** senior
**Topic:** 06-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

At start-up every in-flight request needs the process configuration. Fetching it is expensive and the config service rate-limits hard, so it must be loaded exactly once no matter how many requests arrive at the same moment — otherwise the first second of every deploy is a self-inflicted denial of service.

The code in [initstampede.go](initstampede.go) compiles, hands every caller the right value, and calls the origin dozens of times. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `LoadConfig` so that:

1. `load` is called exactly once, however many callers arrive together.
2. Every caller receives the loaded value.
3. Zero or fewer callers returns an empty non-nil slice, and the run is race-free.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
LoadConfig(1, load) => ["cfg"]
```

**Example 2:**

```
LoadConfig(64, load) => 64 copies of "cfg", load called once
```

**Example 3:**

```
LoadConfig(0, load) => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Check-then-act** | Releasing the lock between the check and the action lets every other goroutine make the same decision. |
| 2 | **`sync.Once`** | Exactly-once initialisation with the waiting built in: late callers block until the first `Do` returns. |
| 3 | **Thundering herd** | The cost is not correctness — every caller gets the right value — it is N calls to a service sized for one. |
| 4 | **Holding a lock across slow work** | Acceptable *here*, because serialising is the entire point of a single-flight guard. |

## Hint

Between reading `loaded` and setting it, what stops the other sixty-three callers from doing the same?

## Validate

```bash
make verify
go test -race ./...
```
