# Job Queue Idle Watchdog

**Level:** middle
**Topic:** 06-concurrency → 02-channels

## Context

An ingest consumer pulls jobs off an in-process queue fed by an upstream reader. If the reader wedges, the consumer must not sit there forever holding a worker slot — it gives up after a period of silence and lets the supervisor restart the reader. A steady stream of jobs, however slow the batch overall, must never trip the watchdog.

## Task

Implement the stubbed function in [idlewatchdog.go](idlewatchdog.go) so that:

1. Jobs are collected in arrival order until `jobs` is closed, which returns `timedOut == false`.
2. If no job arrives within `idle` of the previous one, stop and return `timedOut == true` with what was collected so far.
3. The idle budget restarts after every job — total runtime is not capped.
4. An `idle` of zero or less disables the watchdog entirely; the consumer then only ends on close.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  jobs: a,b then closed, idle 1s
Output: [a b], false
```

**Example 2:**

```
Input:  jobs: silent and open, idle 50ms
Output: nil, true
```

**Example 3:**

```
Input:  jobs: a,b then closed, idle 0 (disabled)
Output: [a b], false
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Nil channel disables a `select` arm | Receiving from a nil channel blocks forever, so a nil timer channel removes the timeout arm — no duplicated `select`. |
| 2 | `Timer.Reset` protocol | Reset is only safe on a stopped, drained timer: `if !timer.Stop() { <-timer.C }` first. |
| 3 | Idle vs. total deadline | Resetting per job measures *silence*; creating one timer up front would cap total runtime instead. |
| 4 | Comma-ok in `select` | Close is an ordinary outcome here and must be told apart from an empty-string job. |

## Hint

Declare `var expiry <-chan time.Time` and leave it nil when `idle <= 0`. Otherwise point it at `timer.C`. One `select`, two arms, and a Stop-drain-Reset after each job.

## Validate

```bash
make verify
```
