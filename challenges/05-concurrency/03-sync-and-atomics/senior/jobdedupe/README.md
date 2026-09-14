# Job Dedupe

**Level:** senior
**Topic:** 05-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

When a dashboard refreshes, thirty tabs ask for the same report at once. The runner collapses those into a single execution: the first caller builds it, the rest wait and share the result. Report generation is billed per run, so a duplicate is real money as well as real latency.

The code in [jobdedupe.go](jobdedupe.go) compiles, has no data races, and builds the same report several times under a burst. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Run` so that:

1. Concurrent callers of the same ID cause exactly one execution.
2. Late callers wait for the in-flight job and return its result.
3. Distinct IDs still run independently, and `Forget` allows a re-run.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
r.Run("report-1", build)   => "report-1.pdf"
```

**Example 2:**

```
32 callers race on "report-1"   => build runs once
```

**Example 3:**

```
r.Run("r", build); r.Forget("r"); r.Run("r", build)   => build runs twice
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`LoadOrStore`** | Insert-if-absent *and* fetch-the-winner, as one atomic map operation. |
| 2 | **Check-then-act on a map** | `Load`, then `Store`, is two operations; every caller can pass the check first. |
| 3 | **Single-flight** | The map slot is the election: whoever installs their job runs it, everyone else waits on it. |
| 4 | **Race-free ≠ correct** | `sync.Map` keeps the detector quiet while the invariant breaks. |

## Hint

Thirty-two callers arrive together and all call `Load` before any of them calls `Store`. What does each of them do next?

## Validate

```bash
make verify
go test -race ./...
```
