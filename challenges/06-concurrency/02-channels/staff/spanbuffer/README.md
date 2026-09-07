# Span Export Window

**Level:** staff
**Topic:** 06-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

The trace exporter ships spans to a collector that accepts a fixed number of concurrent connections. Exceeding that number does not queue — the collector drops the excess on the floor, and the traces are gone. So the exporter runs a **window**: a buffered channel used as a counting semaphore, one slot per permitted in-flight export.

The code acquires a slot before starting each export and releases it in the exporting goroutine, which is exactly the right shape. It compiles, it exports every span, and under a light load it even looks like it is working. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Export` so that:

1. Every span reaches `export` exactly once.
2. **At no instant** are more than `window` exports running concurrently.
3. `Export` returns only after the last export has finished.
4. 100,000 spans stream through a window of 8 with a **goroutine count bounded by the window**, not by the input (`runtime.NumGoroutine()`).
5. A slow exporter applies real backpressure: work must not pile up beyond the window.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Export(in, sink, 4) => every span reaches sink, never more than 4 at once
```

**Example 2:**

```
Export(in, sink, 1) => exports are fully serialised
```

**Example 3:**

```
Export(in, sink, 0) => window collapses to 1
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Buffered channel as a semaphore** | The slot is held for the duration of the work — acquire before, release *after*. |
| 2 | **What the release point means** | Releasing early converts a bounded window into an unbounded goroutine fan-out. |
| 3 | **`defer` ordering** | Deferred calls run LIFO at function exit; a release that must follow the work belongs in a `defer` after the `wg.Done` one, or as the last statement. |
| 4 | **Backpressure** | The producer loop is throttled only while the acquire actually blocks. |
| 5 | **Goroutine ceiling** | A window of 8 means ~8 live workers regardless of whether the input is 10 spans or 100,000. |

## Hint

Trace one goroutine's lifetime and ask precisely *when* its slot becomes available to the next span. Then ask how many goroutines can be inside `export` at the same time if that moment comes before the work rather than after it.

## Validate

```bash
make verify
go test -race ./...
```
