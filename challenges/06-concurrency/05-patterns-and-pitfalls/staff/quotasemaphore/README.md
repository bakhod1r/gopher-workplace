# A Permit Lost on the Error Path

**Level:** staff
**Topic:** 06-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

Each tenant has a paid concurrency quota, enforced by a counting semaphore. It works perfectly in staging, where nothing fails. In production the tenant's throughput degrades over hours — four permits, then three, then two — until the queue stops moving entirely and a restart "fixes" it.

The code in [quotasemaphore.go](quotasemaphore.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `(*Limiter).Do` so that:

1. A permit is taken before the job runs and returned on every exit path.
2. A failing job returns its error *and* its permit.
3. Peak concurrency never exceeds the configured limit.
4. One hundred thousand jobs, a third of them failing, all complete.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  Do(job that succeeds)
Output: nil, permit returned
```

**Example 2:**

```
Input:  Do(job that fails)
Output: the job's error, permit returned
```

_Explanation:_ the error path is the one that leaks.

**Example 3:**

```
Input:  limit 4, 100_000 jobs, every third failing
Output: all jobs run, peak concurrency 4
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Acquire/release symmetry** | Every path out of the critical section must release, or the resource count only ever falls. |
| 2 | **`defer` for release** | The one construct that covers early returns and panics alike. |
| 3 | **Slow-motion deadlock** | A permit leak is not a hang: throughput decays by one permit per failure until it reaches zero. |

## Hint

Count the ways out of this function, then count the receives from `permits`.

## Validate

```bash
make verify
go test -race ./...
```
