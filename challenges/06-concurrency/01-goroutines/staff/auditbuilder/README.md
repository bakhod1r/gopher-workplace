# Audit Builder

**Level:** staff
**Topic:** 06-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The compliance export renders one audit line per event into a `strings.Builder`. Someone parallelised the rendering when the batch grew past a million events. The export now finishes in a quarter of the time and produces a log that is shorter than it should be, with lines spliced into the middle of other lines — in the one artefact the business is legally required to keep intact.

The code in [auditbuilder.go](auditbuilder.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `BuildAuditLog` so that:

1. The log contains every event exactly once, one per line, and nothing else.
2. It holds for 100,000 events rendered by 2, 8 and 32 workers — the graded constraint.
3. `go test -race` reports no data race.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
BuildAuditLog([]string{"a"}, 1)      => "a\n", 2
```

**Example 2:**

```
BuildAuditLog(nil, 4)                => "", 0
```

**Example 3:**

```
BuildAuditLog([]string{"a"}, 0)      => "", 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`strings.Builder` is not goroutine-safe** | It is a `[]byte` and a length. Two writers append at the same offset and one of them disappears. |
| 2 | **Two writes are not one** | Even a mutex per `WriteString` would interleave the newline of one line with the text of another; the *line* is the unit that must be atomic. |
| 3 | **Batch the critical section** | Render locally, take the lock once per worker, append the whole block. `workers` lock acquisitions instead of two per event. |
| 4 | **Builder copy semantics** | A `strings.Builder` must not be copied after first use; pass it by pointer or keep it in one place. |

## Hint

Two workers are inside the builder at the same time. What is the unit of work that has to be indivisible — the write, or the line?

## Validate

```bash
make verify
go test -race ./...
```
