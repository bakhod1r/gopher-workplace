# Billing Meter Spill

**Level:** staff
**Topic:** 06-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

The usage meter forwards every billable sample from the ingest pipeline to the billing consumer. A sample that never arrives is revenue that is never invoiced — and worse, nobody notices, because there is no error, no log line, and the pipeline reports success.

Somebody once saw the meter block when billing fell behind and "fixed" it with a non-blocking send. Latency graphs improved immediately. So did the revenue leak.

The code in [meterspill.go](meterspill.go) compiles and passes any test whose consumer keeps up. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Meter` so that:

1. Every sample sent to `in` arrives on `out`, in order — whatever the buffer sizes, including unbuffered.
2. A consumer slower than the producer causes **backpressure**, never loss.
3. `out` is closed exactly once, after the last sample.
4. 100,000 samples flow through a four-slot output with a **bounded goroutine count** (`runtime.NumGoroutine()`).
5. The meter allocates **nothing per sample** (`testing.AllocsPerRun`).

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Meter(in, out) => every sample sent to in arrives on out
```

**Example 2:**

```
slow consumer, 2000 samples => all 2000 arrive; the producer waits
```

**Example 3:**

```
in closed empty => out is closed with nothing sent
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`select` with `default` is non-blocking** | The `default` arm fires the instant the send cannot proceed — it is an explicit "drop this". |
| 2 | **Blocking is backpressure** | A blocked send is the mechanism that slows the producer down; removing it does not remove the overload, it hides it. |
| 3 | **Load-shedding is a policy decision** | Dropping is legitimate for sampled telemetry and never for billing; the type of data decides. |
| 4 | **Silent failure** | The dropped-sample path returns no error and emits no signal, so the loss is invisible until reconciliation. |
| 5 | **Buffer size is not correctness** | A bigger `out` buffer makes the drop rarer, never impossible. |

## Hint

Ask what the `default` arm does with the sample it was given, and what the producer learns about it. Then ask when that arm is taken — and note that a larger buffer only changes *how often*, not *whether*.

## Validate

```bash
make verify
go test -race ./...
```
