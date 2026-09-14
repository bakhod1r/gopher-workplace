# Audit Exporter

**Level:** senior
**Topic:** 05-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The audit exporter ships each day's rows to the compliance bucket. Whoever calls it records per-row outcomes into the audit log, and an audit log written from half-finished results is worse than no audit log.

The code in [auditexporter.go](auditexporter.go) compiles, reads plausibly, and is wrong: the function returns before its workers have finished. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `ExportAuditRows` so that:

1. One goroutine per row, results written into the caller's slice in input order.
2. `Wait` must observe every goroutine — the counter has to be raised **before** the goroutine can possibly run.
3. The returned slice is complete: no worker is still writing into it.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
ExportAuditRows([]string{"a", "b"}, ok)    => [<nil> <nil>]
```

**Example 2:**

```
ExportAuditRows([]string{"a", "bad"}, f)   => [<nil> errRejected]
```

**Example 3:**

```
ExportAuditRows(nil, ok)                   => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`WaitGroup` counter ordering** | `Add` must happen-before `Wait`. Calling `Add` inside the goroutine races with `Wait` and usually loses. |
| 2 | **Goroutine scheduling** | Nothing guarantees a new goroutine runs before the parent's next statement — it may not run for a long time. |
| 3 | **Data race** | A worker still writing `errs[i]` after the caller reads the slice is a race the detector will flag. |
| 4 | **Passing loop values as arguments** | Passing `i` and the item in keeps each goroutine bound to its own slot. |

## Hint

Ask what the counter reads at the instant `wg.Wait()` executes if the scheduler has not run a single goroutine yet.

## Validate

```bash
make verify
go test -race ./...
```
