# A Queue Sized From the Workload

## Intuition

A pipeline stage's memory is its queue depth times its element size — a constant the code should choose deliberately. Deriving that depth from the source channel exports the decision to the caller: hand it a source buffered for a full replay, and the stage silently promises to hold a full replay in memory. Each stage is individually correct; together they retain everything.

## Approach

1. Size the stage queue from the pipeline's own constant: `make(chan Record, MaxStageBuffer)`.
2. Keep the loop as it is — a bounded queue makes it block, which is back-pressure working.
3. `defer close(out)` so the downstream stage terminates.
4. Nothing else changes: throughput comes from the bound, not from the buffer.

## Solution

```go
// Package ingeststages — Gopher Workplace challenge.
package ingeststages

// Record is one telemetry record travelling through the ingest pipeline.
type Record struct {
	ID      int
	Payload []byte
}

// MaxStageBuffer is the deepest queue any stage of the pipeline may hold. The
// pipeline runs at line rate with millions of records an hour, so the queue
// depth — not the record count — is what fixes the steady-state memory of the
// process. A stage that sizes its queue from the workload holds the workload.
const MaxStageBuffer = 64

// StartIngest starts the enrichment stage over in and returns the stage's
// output channel, closed when in is drained.
//
// Examples:
//
//	cap(StartIngest(in, enrich)) <= MaxStageBuffer
//	StartIngest(closed empty in, enrich) => a channel that closes at once
//	every record on in comes out enriched, in order
func StartIngest(in <-chan Record, enrich func(Record) Record) <-chan Record {
	out := make(chan Record, MaxStageBuffer)

	go func() {
		defer close(out)
		for rec := range in {
			out <- enrich(rec)
		}
	}()

	return out
}
```

## Walkthrough

- `source_sized_from_the_workload` builds a source buffered for all 100,000 records, as a replay tool would.
- The defect copies that capacity, so the enrichment stage allocates a queue for 100,000 records — the test reads `cap(out)` and fails on the spot.
- With `MaxStageBuffer`, the queue holds 64 records no matter what the source does, and the producer blocks instead of the stage growing.
- The line-rate test then checks that all 100,000 records still arrive with the right checksum and that no goroutine is left behind.

## Pitfalls

- The defect: `make(chan Record, cap(in))` sizes the stage from its source, so steady-state memory scales with the workload. Fix: use the stage's own bound.
- "Just buffer more" as a latency fix — it converts a throughput problem into a memory problem.
- Unbuffered stages everywhere, which is bounded but pays a scheduler handoff per record.
- Measuring the pipeline with an unbuffered source, where the defect is invisible.
