# Dedupe TTL

**Level:** staff
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The broker delivers at least once, so a redelivery of a message seen inside the window is a duplicate and must be dropped. The window is finite deliberately: this process handles millions of ids a day, and remembering all of them is an out-of-memory kill — which is itself a duplicate-delivery storm, because everything in flight is redelivered when the pod restarts.

The clock is injected so the behaviour can be driven exactly.

The code in [dedupettl.go](dedupettl.go) compiles, is race-free, and suppresses duplicates correctly. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `FirstTime` so that:

1. The first delivery of an id is new, and redeliveries inside the window are not.
2. A delivery after the window has passed is new again.
3. The window holds at most about one window's worth of ids, not the whole day's.
4. Expiring old ids never drops ids that are still inside the window.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
FirstTime("m1") => true; immediately again => false
```

**Example 2:**

```
FirstTime("m1"); +2×ttl; FirstTime("m1")  => true
```

**Example 3:**

```
200s of traffic, 60s window  => roughly a minute of ids retained
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A window has two ends** | Recording an id is half the job; forgetting it is the other half. |
| 2 | **Timestamps, not just membership** | The stored value is what makes "inside the window" answerable. |
| 3 | **Lazy eviction** | Sweeping on write needs no background goroutine and no extra lock. |
| 4 | **Unbounded state is an outage** | The OOM kill causes the very duplicate storm the window exists to absorb. |

## Hint

The map stores a timestamp for every id. Where is that timestamp ever read?

## Validate

```bash
make verify
go test -race ./...
```
