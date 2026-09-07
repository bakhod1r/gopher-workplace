# Job Queue Worker Pool

**Level:** senior
**Topic:** 06-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The job runner hands queue positions to a pool of workers over a channel; each worker writes its receipt into the slot it was given, so the output stays in queue order without any locking.

The code in [queuenoclose.go](queuenoclose.go) compiles, processes every job correctly, and never returns. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `ProcessQueue` so that:

1. Every job is handled exactly once and its receipt lands in the matching slot.
2. The workers finish once the queue is exhausted, so `wg.Wait()` returns.
3. An empty queue returns an empty non-nil slice.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
ProcessQueue(["a" "b"], 2, handle) => ["ok:a" "ok:b"]
```

**Example 2:**

```
ProcessQueue(["a"], 4, handle) => ["ok:a"]
```

**Example 3:**

```
ProcessQueue(nil, 2, handle) => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`for range` over a channel** | It ends on close, and only on close. An open, empty channel blocks forever. |
| 2 | **Who closes** | The sender closes. Here that is the feeder goroutine, and nobody else can know when it is finished. |
| 3 | **`defer close`** | Covers the early-return paths a trailing `close` misses. |
| 4 | **Deadlock, not corruption** | Every job is processed correctly — the pool simply never admits it is done. |

## Hint

The workers are waiting to be told something. Who says it?

## Validate

```bash
make verify
go test -race ./...
```
